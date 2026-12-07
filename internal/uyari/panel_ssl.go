package uyari

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"
)

const panelCertYol = "/etc/ssl/sanalcp/panel.crt"
const panelKeyYol = "/etc/ssl/sanalcp/panel.key"

// panelSSLState: panel özel alan adı SSL uyarısının tekrar gönderilmesini önler
// (uyari_durumlari tablosu domains.id'ye FK bağlı olduğu için panel düzeyi bellek içi tutulur).
var (
	panelSSLMu    sync.Mutex
	panelSSLDurum Durum
	panelSSLHata  string
)

// PanelSSLKontrol: panelin kendi özel alan adının (panel_ayarlari.ozel_domain)
// SSL bitiş tarihini ve yenileme hatasını denetler; bitişe <=14 gün kaldığında
// uyarı, <=3 gün kaldığında veya yenileme hatası oluştuğunda kritik bildirim gönderir.
func PanelSSLKontrol(ctx context.Context, db *sql.DB, g Gonderici, simdi time.Time) error {
	ayar, err := AyarOku(ctx, db)
	if err != nil {
		return err
	}
	var ozelDomain, sslDurum, sslBitis, sslHata sql.NullString
	err = db.QueryRowContext(ctx,
		`SELECT ozel_domain, ssl_durum, COALESCE(DATE_FORMAT(ssl_bitis,'%Y-%m-%d'),''), COALESCE(ssl_hata,'')
		 FROM panel_ayarlari WHERE id=1`).
		Scan(&ozelDomain, &sslDurum, &sslBitis, &sslHata)
	if err != nil {
		return err
	}
	if ozelDomain.String == "" || sslDurum.String != "aktif" {
		panelSSLMu.Lock()
		panelSSLDurum = ""
		panelSSLHata = ""
		panelSSLMu.Unlock()
		return nil
	}

	var bitis *time.Time
	if t, err := time.Parse("2006-01-02", sslBitis.String); err == nil {
		bitis = &t
	}
	d, ok := SSLDurum(true, "letsencrypt", bitis, simdi)
	if !ok {
		return nil
	}

	gun := kalanGun(*bitis, simdi)
	yeniHata := sslHata.String

	panelSSLMu.Lock()
	eskiDurum := panelSSLDurum
	eskiHata := panelSSLHata
	panelSSLDurum = d
	panelSSLHata = yeniHata
	panelSSLMu.Unlock()

	var satirlar []string
	// Panel SSL durumu bozulduğunda veya düzeldiğinde (ilk turda bile uyarı/hata varsa bildir!).
	if d != eskiDurum && (d != Ok || eskiDurum != "") {
		satirlar = append(satirlar, mesaj(ayar.Dil, ozelDomain.String+" (Panel)", "ssl", d, gun))
	}
	if yeniHata != "" && yeniHata != eskiHata {
		if ayar.Dil == "en" {
			satirlar = append(satirlar, fmt.Sprintf("🔴 %s (Panel) — SSL renewal failed: %s", ozelDomain.String, yeniHata))
		} else {
			satirlar = append(satirlar, fmt.Sprintf("🔴 %s (Panel) — SSL yenilemesi başarısız: %s", ozelDomain.String, yeniHata))
		}
	}

	if len(satirlar) > 0 && ayar.Acik && ayar.kanalVar() {
		metin := "SanalCP"
		for _, s := range satirlar {
			metin += "\n" + s
		}
		if err := g.Gonder(ctx, ayar, metin); err != nil {
			log.Printf("uyari: panel SSL bildirimi gönderilemedi: %v", err)
		}
	}
	return nil
}
