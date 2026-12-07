package panelayarlari

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"sanalcp/internal/provisioner"
)

const (
	acmeAccountConfYol = "/root/.acme.sh/account.conf"
	acmeLogYol         = "/root/.acme.sh/acme.sh.log"
	panelSSLAraligi    = 12 * time.Hour
	panelSSLEsikGun    = 20
)

// AcmeLogEtkinlestir: /root/.acme.sh/account.conf içinde LOG_FILE tanımlı değilse
// /root/.acme.sh/acme.sh.log'u etkinleştirir. acme.sh cron'u stdout'u /dev/null'a
// attığı için bu ayar olmadan başarısız yenileme denemelerinin izi kalmaz.
func AcmeLogEtkinlestir() {
	if err := acmeLogEtkinlestirYol(acmeAccountConfYol); err != nil {
		log.Printf("acme.sh log ayarı güncellenemedi: %v", err)
	}
}

func acmeLogEtkinlestirYol(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	icerik := string(b)
	var eklenecek []string
	if !satirVarMi(icerik, "LOG_FILE=") {
		eklenecek = append(eklenecek, "LOG_FILE='"+acmeLogYol+"'")
	}
	if !satirVarMi(icerik, "LOG_LEVEL=") {
		eklenecek = append(eklenecek, "LOG_LEVEL='1'")
	}
	if len(eklenecek) == 0 {
		return nil
	}
	if len(icerik) > 0 && !strings.HasSuffix(icerik, "\n") {
		icerik += "\n"
	}
	icerik += strings.Join(eklenecek, "\n") + "\n"
	return os.WriteFile(path, []byte(icerik), 0600)
}

func satirVarMi(icerik, onEk string) bool {
	for _, satir := range strings.Split(icerik, "\n") {
		s := strings.TrimSpace(satir)
		if strings.HasPrefix(s, onEk) && strings.Trim(strings.TrimPrefix(s, onEk), "'\"") != "" {
			return true
		}
	}
	return false
}

// PanelSSLYenileRun: panel özel alan adı sertifikası için 12 saatlik güvenlik ağı.
// acme.sh cron'u bitişe 30 gün kala yeniler; 20 gün eşiği ona öncelik bırakır,
// yenileyemediyse panel kendi akışıyla yenilemeyi dener ve hatayı DB'ye yazar.
func PanelSSLYenileRun(ctx context.Context, db *sql.DB) {
	t := time.NewTimer(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if err := PanelSSLYenileKontrol(ctx, db, time.Now()); err != nil && ctx.Err() == nil {
			log.Printf("panel-ssl-yenile: %v", err)
		}
		t.Reset(panelSSLAraligi)
	}
}

// PanelSSLYenileKontrol: panel özel alan adı sertifikasının bitiş tarihini dosyadan
// okuyup DB ile senkronlar; 20 günden az kaldıysa yenilemeyi dener.
func PanelSSLYenileKontrol(ctx context.Context, db *sql.DB, simdi time.Time) error {
	var ozelDomain, sslDurum, dbBitis sql.NullString
	err := db.QueryRowContext(ctx,
		`SELECT ozel_domain, ssl_durum, COALESCE(DATE_FORMAT(ssl_bitis,'%Y-%m-%d'),'') FROM panel_ayarlari WHERE id=1`).
		Scan(&ozelDomain, &sslDurum, &dbBitis)
	if err != nil {
		return err
	}
	domain := strings.TrimSpace(ozelDomain.String)
	if domain == "" || sslDurum.String != "aktif" {
		return nil
	}

	bitis, ok := provisioner.CertBitis(certYol, keyYol)
	if !ok {
		return nil
	}

	// acme.sh cron'u zaten yenilediyse DB tarihini güncelle ve eski hatayı temizle.
	if !simdi.Add(panelSSLEsikGun * 24 * time.Hour).After(bitis) {
		if bitis.Format("2006-01-02") != dbBitis.String {
			_, err = db.ExecContext(ctx, `UPDATE panel_ayarlari SET ssl_bitis=?, ssl_hata=NULL WHERE id=1`, bitis.Format("2006-01-02"))
			return err
		}
		return nil
	}

	sslCtx, cancel := context.WithTimeout(ctx, 7*time.Minute)
	defer cancel()
	durum, hata, yeniBitis := sslKur(sslCtx, domain)
	if durum != "aktif" {
		log.Printf("panel-ssl-yenile: %s yenilenemedi: %s", domain, hata)
		// Mevcut sertifika hâlâ kurulu olduğundan ssl_durum='aktif' korunur;
		// hata metni UI ve uyarı döngüsünde görünür olsun diye ssl_hata'ya yazılır.
		if len(hata) > 500 {
			hata = hata[:500]
		}
		_, err = db.ExecContext(ctx, `UPDATE panel_ayarlari SET ssl_bitis=?, ssl_hata=? WHERE id=1`,
			bitis.Format("2006-01-02"), hata)
		return err
	}

	if yeniBitis == "" {
		yeniBitis = bitis.Format("2006-01-02")
	}
	log.Printf("panel-ssl-yenile: %s yenilendi (yeni bitiş: %s)", domain, yeniBitis)
	_, err = db.ExecContext(ctx, `UPDATE panel_ayarlari SET ssl_bitis=?, ssl_hata=NULL WHERE id=1`, yeniBitis)
	return err
}
