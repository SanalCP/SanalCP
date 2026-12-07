package monitor

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProbe_SSRFEngelli(t *testing.T) {
	// Dinleyen bir yerel sunucu: bağlantı kurulur, ardından iç IP olduğu için kesilmeli.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	h := Probe(strings.TrimPrefix(srv.URL, "http://"))
	if h.Erisilebilir || !strings.Contains(h.Hata, "engellendi") {
		t.Fatalf("loopback probu engellenmedi: %+v", h)
	}
}

func TestProbe_CookieYenidenKullanirVeHeadFallback(t *testing.T) {
	var methods []string
	var cookies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if c, err := r.Cookie("PHPSESSID"); err == nil {
			cookies = append(cookies, c.Value)
		} else {
			cookies = append(cookies, "")
			http.SetCookie(w, &http.Cookie{Name: "PHPSESSID", Value: "sabitsess123", Path: "/"})
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	dial := (&net.Dialer{Timeout: 2 * time.Second}).DialContext
	h1 := probeWithDialer(srv.URL, dial)
	if !h1.Erisilebilir || h1.DurumKodu != 200 {
		t.Fatalf("ilk probe başarısız: %+v", h1)
	}
	h2 := probeWithDialer(srv.URL, dial)
	if !h2.Erisilebilir || h2.DurumKodu != 200 {
		t.Fatalf("ikinci probe başarısız: %+v", h2)
	}
	if len(methods) != 4 || methods[0] != "HEAD" || methods[1] != "GET" {
		t.Fatalf("HEAD→GET fallback bekleniyordu, gelen: %v", methods)
	}
	if len(cookies) != 2 || cookies[0] != "" || cookies[1] != "sabitsess123" {
		t.Fatalf("ikinci istekte PHPSESSID geri gönderilmeliydi, gelen: %v", cookies)
	}
}
