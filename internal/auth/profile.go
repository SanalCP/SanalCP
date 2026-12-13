package auth

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"

	"sanalcp/internal/httpx"
	"sanalcp/internal/panelbayrak"
)

// claims: isteğin doğrulanmış kimliği. Bu paketteki yedi uç da
// middleware.RequireAuth'un ARKASINDA (bkz. cmd/server/main.go), dolayısıyla
// context'teki değer daima doludur ve imza + hesap durumu + rol +
// auth_version + boşta kalma kontrollerinden geçmiştir.
//
// 🔴 Eskiden burada JWT, Authorization başlığından YENİDEN ayrıştırılıyordu.
// İki ayrı arızası vardı:
//
//  1. Oturum HttpOnly çereze taşınınca başlık ortadan kalktı; yedi uç birden
//     401 "oturum yok" döndü. Bunlardan biri (GET /dashboard-duzen) anasayfa
//     açılışında çağrıldığı için istemcinin 401 yakalayıcısı kullanıcıyı
//     giriş yapar yapmaz çıkartıyordu — panele hiç girilemiyordu.
//  2. Çerezden önce de bozuktu: `scp_…` API token'lı bir istekte RequireAuth
//     kimliği veritabanından çözüp context'e koyar, ama buradaki ayrıştırma
//     `scp_…` değerini JWT sanıp başarısız olurdu. Yani API token'ları bu
//     yedi uca hiçbir zaman erişemiyordu.
//
// Kimliğin tek kaynağı context'tir; handler'lar onu yeniden türetmemeli.
func (h *Handlers) claims(r *http.Request) *Claims { return ClaimsFrom(r) }

// PUT /me — profil bilgileri (ad soyad + e-posta + tercihler)
func (h *Handlers) ProfilGuncelle(w http.ResponseWriter, r *http.Request) {
	c := h.claims(r)
	if c == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "oturum yok")
		return
	}
	var b struct {
		AdSoyad    string `json:"ad_soyad"`
		Eposta     string `json:"eposta"`
		TercihTema string `json:"tercih_tema"`
		TercihDil  string `json:"tercih_dil"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "geçersiz gövde")
		return
	}
	b.AdSoyad = strings.TrimSpace(b.AdSoyad)
	b.Eposta = strings.TrimSpace(b.Eposta)
	if b.Eposta != "" && !strings.Contains(b.Eposta, "@") {
		httpx.WriteError(w, http.StatusBadRequest, "geçersiz e-posta adresi")
		return
	}
	tema := "system"
	if b.TercihTema == "light" || b.TercihTema == "dark" || b.TercihTema == "system" {
		tema = b.TercihTema
	}
	dil := "tr"
	if b.TercihDil == "en" {
		dil = "en"
	}
	if _, err := h.DB.Exec(
		`UPDATE users SET full_name=?, email=?, tercih_tema=?, tercih_dil=?, updated_at=NOW() WHERE id=?`,
		b.AdSoyad, b.Eposta, tema, dil, c.UserID); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "güncellenemedi")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /me/parola — kendi parolasını değiştir; root sistem parolasını kullanır.
func (h *Handlers) ParolaDegistir(w http.ResponseWriter, r *http.Request) {
	c := h.claims(r)
	if c == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "oturum yok")
		return
	}
	var b struct {
		Mevcut string `json:"mevcut"`
		Yeni   string `json:"yeni"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "geçersiz gövde")
		return
	}
	if ok, neden := ParolaGucluMu(b.Yeni); !ok {
		httpx.WriteError(w, http.StatusBadRequest, "yeni "+neden)
		return
	}

	// root'un parolası sistemdedir (/etc/shadow), panel DB'sinde değil —
	// doğrulama shadow'dan, değiştirme chpasswd ile. Diğer tüm roller
	// (admin/bayi/müşteri) kendi users.password_hash kaydını kullanır.
	if KullaniciRootMu(c.Username) {
		// Panel root girişi KAPALIYKEN panel /etc/shadow'a hiç dokunmaz —
		// giriş kapısıyla (bkz. Login) aynı ilke. Bayrak kapatıldıktan sonra
		// hâlâ elinde root oturumu olan bir istemci bu uçtan sistem
		// parolasını değiştirmeye devam edemesin diye.
		//
		// Burada Login'deki genel mesaj KULLANILMAZ: çağıran zaten kimlik
		// doğrulamış bir root oturumu, yani sızdırılacak bir bilgi yok;
		// ne yapması gerektiğini söyleyen açık bir mesaj daha doğru.
		if !panelbayrak.RootGirisiAcik(r.Context(), h.DB) {
			WriteAudit(h.DB, c.UserID, "root", httpx.ClientIP(r), "auth.parola", "root", false)
			httpx.WriteError(w, http.StatusForbidden,
				"panel root girişi kapalı; sunucu root parolası SSH üzerinden 'passwd' ile değiştirilir")
			return
		}
		if !rootParolaDogrulaFn(b.Mevcut) {
			WriteAudit(h.DB, c.UserID, "root", httpx.ClientIP(r), "auth.parola", "root", false)
			httpx.WriteError(w, http.StatusUnauthorized, "mevcut parola hatalı")
			return
		}
		cmd := exec.Command("chpasswd")
		cmd.Stdin = strings.NewReader("root:" + b.Yeni)
		if out, err := cmd.CombinedOutput(); err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "parola değiştirilemedi: "+strings.TrimSpace(string(out)))
			return
		}
		sonuc, err := h.DB.Exec(`UPDATE users SET auth_version=auth_version+1, updated_at=NOW() WHERE id=?`, c.UserID)
		if err != nil {
			httpx.WriteError(w, http.StatusInternalServerError, "oturumlar sonlandırılamadı")
			return
		}
		if adet, err := sonuc.RowsAffected(); err != nil || adet != 1 {
			httpx.WriteError(w, http.StatusInternalServerError, "oturumlar sonlandırılamadı")
			return
		}
		WriteAudit(h.DB, c.UserID, "root", httpx.ClientIP(r), "auth.parola", "root", true)
		// auth_version tüm mevcut oturumları sunucuda geçersizleştirir;
		// bu tarayıcıdaki HttpOnly çerezi de aynı yanıtta kaldır.
		OturumCerezSil(w, r)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

	var mevcutHash string
	if err := h.DB.QueryRow(`SELECT password_hash FROM users WHERE id=?`, c.UserID).Scan(&mevcutHash); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "hesap okunamadı")
		return
	}
	if !ParolaEslesiyorMu(mevcutHash, b.Mevcut) {
		WriteAudit(h.DB, c.UserID, c.Username, httpx.ClientIP(r), "auth.parola", c.Username, false)
		httpx.WriteError(w, http.StatusUnauthorized, "mevcut parola hatalı")
		return
	}
	yeniHash, err := ParolaHashle(b.Yeni)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	sonuc, err := h.DB.Exec(`UPDATE users SET password_hash=?, auth_version=auth_version+1, updated_at=NOW() WHERE id=?`, yeniHash, c.UserID)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "parola değiştirilemedi")
		return
	}
	if adet, err := sonuc.RowsAffected(); err != nil || adet != 1 {
		httpx.WriteError(w, http.StatusInternalServerError, "parola değiştirilemedi")
		return
	}
	WriteAudit(h.DB, c.UserID, c.Username, httpx.ClientIP(r), "auth.parola", c.Username, true)
	OturumCerezSil(w, r)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /me/2fa/setup — yeni secret üret (henüz aktifleştirilmez), otpauth URI döndür
func (h *Handlers) TwoFASetup(w http.ResponseWriter, r *http.Request) {
	c := h.claims(r)
	if c == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "oturum yok")
		return
	}
	secret, err := TOTPGenerateSecret()
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "secret üretilemedi")
		return
	}
	uri := TOTPURI(secret, c.Username, "SanalCP")
	resp := map[string]any{
		"secret":      secret,
		"otpauth":     uri, // geriye dönük uyum (elle giriş fallback)
		"otpauth_uri": uri,
	}
	// QR PNG data-URI (authenticator ile taransın). Üretilemezse elle giriş fallback kalır.
	if dataURI, err := TOTPQRDataURI(uri); err == nil {
		resp["qr_data_uri"] = dataURI
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, resp)
}

// POST /me/2fa/enable — {secret, kod}: kod secret ile doğrulanırsa 2FA açılır
func (h *Handlers) TwoFAEnable(w http.ResponseWriter, r *http.Request) {
	c := h.claims(r)
	if c == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "oturum yok")
		return
	}
	var b struct {
		Secret string `json:"secret"`
		Kod    string `json:"kod"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "geçersiz gövde")
		return
	}
	b.Secret = strings.TrimSpace(b.Secret)
	adim, ok := TOTPVerifyAdim(b.Secret, b.Kod, -1)
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "kod doğrulanamadı — uygulamadaki 6 haneli kodu girin")
		return
	}
	sonuc, err := h.DB.ExecContext(r.Context(),
		`UPDATE users SET totp_secret=?, totp_enabled=1, totp_last_step=?, auth_version=auth_version+1 WHERE id=? AND auth_version=? AND totp_enabled=0`,
		b.Secret, adim, c.UserID, c.Version)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "kaydedilemedi")
		return
	}
	if adet, err := sonuc.RowsAffected(); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "kaydedilemedi")
		return
	} else if adet != 1 {
		httpx.WriteError(w, http.StatusConflict, "2FA veya oturum durumu değişti")
		return
	}
	WriteAudit(h.DB, c.UserID, c.Username, httpx.ClientIP(r), "auth.2fa.enable", c.Username, true)
	// auth_version bütün oturumları iptal eder; bu tarayıcı da yeniden girmeli.
	OturumCerezSil(w, r)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// POST /me/2fa/disable — {kod}: geçerli kodla 2FA kapatılır
func (h *Handlers) TwoFADisable(w http.ResponseWriter, r *http.Request) {
	c := h.claims(r)
	if c == nil {
		httpx.WriteError(w, http.StatusUnauthorized, "oturum yok")
		return
	}
	var b struct {
		Kod string `json:"kod"`
	}
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "geçersiz gövde")
		return
	}
	var secret string
	var etkin int
	if err := h.DB.QueryRowContext(r.Context(),
		`SELECT totp_enabled, totp_secret FROM users WHERE id=?`, c.UserID).
		Scan(&etkin, &secret); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "2FA durumu doğrulanamadı")
		return
	}
	if etkin != 1 || !TOTPVerify(secret, b.Kod) {
		httpx.WriteError(w, http.StatusBadRequest, "kod doğrulanamadı")
		return
	}
	sonuc, err := h.DB.ExecContext(r.Context(),
		`UPDATE users SET totp_secret='', totp_enabled=0, totp_last_step=0, auth_version=auth_version+1 WHERE id=? AND auth_version=? AND totp_enabled=1 AND totp_secret=?`,
		c.UserID, c.Version, secret)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "kapatılamadı")
		return
	}
	if adet, err := sonuc.RowsAffected(); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "kapatılamadı")
		return
	} else if adet != 1 {
		httpx.WriteError(w, http.StatusConflict, "2FA veya oturum durumu değişti")
		return
	}
	WriteAudit(h.DB, c.UserID, c.Username, httpx.ClientIP(r), "auth.2fa.disable", c.Username, true)
	OturumCerezSil(w, r)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"ok": true})
}
