// Package monitor: ek izleme endpoint'leri — top işlemler + domain HTTP sağlık probe'u
package monitor

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"sanalcp/internal/httpx"
	"sanalcp/internal/middleware"

	"github.com/go-chi/chi/v5"
)

type Process struct {
	PID   int     `json:"pid"`
	User  string  `json:"user"`
	CPU   float64 `json:"cpu_yuzde"`
	Mem   float64 `json:"mem_yuzde"`
	Komut string  `json:"komut"`
}

type Handlers struct {
	DB *sql.DB
}

// GET /system/processes?n=15&sirala=cpu|mem
func Processes(w http.ResponseWriter, r *http.Request) {
	// DEMO: ps çıktısı diğer cron/ops komutlarının tam komut satırını (ve
	// olası sırlarını) sızdırabilir — ham metin, tek alan gibi maskelenemez.
	if middleware.DemoPaneliMi(r) {
		httpx.WriteError(w, http.StatusForbidden, "demo modunda kullanılamaz")
		return
	}
	n := 15
	if s := r.URL.Query().Get("n"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= 100 {
			n = v
		}
	}
	sortBy := r.URL.Query().Get("sirala")
	sortFlag := "-pcpu"
	if sortBy == "mem" {
		sortFlag = "-pmem"
	}

	cmd := exec.Command("ps", "-eo", "pid,user:32,pcpu,pmem,args", "--no-headers", "--sort="+sortFlag)
	out, err := cmd.Output()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "ps okunamadı: "+err.Error())
		return
	}
	lines := strings.Split(string(out), "\n")
	procs := make([]Process, 0, n)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) < 5 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		cpu, _ := strconv.ParseFloat(f[2], 64)
		mem, _ := strconv.ParseFloat(f[3], 64)
		komut := strings.Join(f[4:], " ")
		if len(komut) > 120 {
			komut = komut[:120] + "…"
		}
		procs = append(procs, Process{PID: pid, User: f[1], CPU: cpu, Mem: mem, Komut: komut})
		if len(procs) >= n {
			break
		}
	}
	httpx.WriteJSON(w, http.StatusOK, procs)
}

type SSLBilgi struct {
	Gecerli     bool   `json:"gecerli"`
	BitisTarihi string `json:"bitis_tarihi"`
	KalanGun    int    `json:"kalan_gun"`
	Cikaran     string `json:"cikaran,omitempty"`
	OznName     string `json:"ozne,omitempty"`
}

type DomainHealth struct {
	URL           string    `json:"url"`
	DurumKodu     int       `json:"durum_kodu"`
	YanitSuresiMs float64   `json:"yanit_suresi_ms"`
	Erisilebilir  bool      `json:"erisilebilir"`
	Hata          string    `json:"hata,omitempty"`
	Sema          string    `json:"sema"` // "http" | "https"
	SSL           *SSLBilgi `json:"ssl,omitempty"`
	Boyut         int64     `json:"boyut_byte"`
	Server        string    `json:"server,omitempty"`
}

// GET /domains/{id}/health
// HTTPS önce dener; bağlanamazsa HTTP'ye düşer. SSL bilgisi cert'ten okunur.
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var alanAdi, ipv4 string
	err := h.DB.QueryRowContext(r.Context(),
		`SELECT alan_adi, ipv4 FROM domains WHERE id=?`, id).Scan(&alanAdi, &ipv4)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteError(w, http.StatusNotFound, "domain bulunamadı")
		return
	}
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "DB hata: "+err.Error())
		return
	}

	httpx.WriteJSON(w, http.StatusOK, Probe(alanAdi))
}

// Probe: HTTPS önce dener; bağlanamazsa HTTP'ye düşer (uyarı döngüsü de kullanır).
func Probe(alanAdi string) DomainHealth {
	res := probe("https://" + alanAdi)
	res.Sema = "https"
	if !res.Erisilebilir {
		// HTTPS başarısız → HTTP'ye düş
		alt := probe("http://" + alanAdi)
		if alt.Erisilebilir {
			alt.Sema = "http"
			return alt
		}
	}
	return res
}

// errSSRFBlocked: çözümlenen IP loopback/link-local (bulut metadata dahil)/özel
// aralıkta — müşterinin domaini DNS'i kendi kontrolünde olduğundan (DNS rebinding)
// bu kontrol her bağlantıda (ilk istek + her redirect) tekrar uygulanır.
var errSSRFBlocked = errors.New("hedef adres iç/özel bir IP aralığına çözümleniyor — engellendi")

func ssrfBlockedIP(ip net.IP) bool {
	return ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() || ip.IsPrivate()
}

// ssrfSafeDialContext: bağlantı gerçek TCP handshake'iyle kurulduktan SONRA
// uzak IP'yi kontrol eder (DNS-time değil connect-time doğrulama) — böylece
// TOCTOU/DNS-rebinding ile kontrolü atlatmak mümkün olmaz.
func ssrfSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	conn, err := (&net.Dialer{Timeout: 6 * time.Second}).DialContext(ctx, network, addr)
	if err != nil {
		return nil, err
	}
	host, _, splitErr := net.SplitHostPort(conn.RemoteAddr().String())
	if splitErr == nil && ssrfBlockedIP(net.ParseIP(host)) {
		conn.Close()
		return nil, errSSRFBlocked
	}
	return conn, nil
}

// probeJars: her izlenen host için kalıcı cookie jar. Oturum başlatan PHP
// sitelerinde (PHPSESSID) monitörün her 5 dakikada bir yeni oturum dosyası
// üretip inode kotasını doldurmasını engeller.
var (
	probeJarsMu sync.Mutex
	probeJars   = map[string]*cookiejar.Jar{}
)

func jarForTarget(targetURL string) http.CookieJar {
	u, err := url.Parse(targetURL)
	if err != nil || u.Host == "" {
		return nil
	}
	key := strings.ToLower(u.Host)
	probeJarsMu.Lock()
	defer probeJarsMu.Unlock()
	if j, ok := probeJars[key]; ok {
		return j
	}
	if len(probeJars) >= 512 {
		// Bellek sınırı: çok fazla geçici host birikirse sıfırla.
		probeJars = map[string]*cookiejar.Jar{}
	}
	j, err := cookiejar.New(nil)
	if err != nil {
		return nil
	}
	probeJars[key] = j
	return j
}

func probe(targetURL string) DomainHealth {
	return probeWithDialer(targetURL, ssrfSafeDialContext)
}

func probeWithDialer(targetURL string, dialFn func(context.Context, string, string) (net.Conn, error)) DomainHealth {
	res := DomainHealth{URL: targetURL}

	tlsCfg := &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}
	tr := &http.Transport{
		TLSClientConfig:       tlsCfg,
		DisableKeepAlives:     true,
		ResponseHeaderTimeout: 6 * time.Second,
		DialContext:           dialFn,
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   8 * time.Second,
		Jar:       jarForTarget(targetURL),
		// 5 yönlendirmeye kadar takip et
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	doReq := func(method string) (*http.Response, error) {
		req, err := http.NewRequest(method, targetURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "SanalCP-Monitor/1.0")
		req.Header.Set("Accept", "text/html,*/*")
		return client.Do(req)
	}

	start := time.Now()
	// Önce HEAD dene (gövde indirme maliyetini azaltır); 405/501 dönen sitelerde GET'e düş.
	resp, err := doReq(http.MethodHead)
	if err == nil && (resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented) {
		resp.Body.Close()
		resp, err = doReq(http.MethodGet)
	}
	res.YanitSuresiMs = float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		res.Hata = err.Error()
		return res
	}
	defer resp.Body.Close()
	res.Erisilebilir = true
	res.DurumKodu = resp.StatusCode
	res.Server = resp.Header.Get("Server")
	res.Boyut = resp.ContentLength

	// SSL cert bilgisi (TLS bağlantısı varsa)
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		c := resp.TLS.PeerCertificates[0]
		now := time.Now()
		kalan := int(c.NotAfter.Sub(now).Hours() / 24)
		res.SSL = &SSLBilgi{
			Gecerli:     now.Before(c.NotAfter) && now.After(c.NotBefore),
			BitisTarihi: c.NotAfter.Format("2006-01-02"),
			KalanGun:    kalan,
			Cikaran:     c.Issuer.CommonName,
			OznName:     c.Subject.CommonName,
		}
	}
	return res
}
