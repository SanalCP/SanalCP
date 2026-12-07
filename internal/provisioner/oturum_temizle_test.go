package provisioner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOturumTemizleKoku(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 12, 5, 16, 0, 0, 0, time.UTC)

	tmpDir := filepath.Join(root, "c_demo_com", "tmp")
	sessDir := filepath.Join(tmpDir, "sessions")
	if err := os.MkdirAll(sessDir, 0750); err != nil {
		t.Fatal(err)
	}

	yaz := func(path, icerik string, yas time.Duration) {
		t.Helper()
		if err := os.WriteFile(path, []byte(icerik), 0600); err != nil {
			t.Fatal(err)
		}
		ts := now.Add(-yas)
		if err := os.Chtimes(path, ts, ts); err != nil {
			t.Fatal(err)
		}
	}

	// Silinmeli: 77 bayt anonim oturum, 3 günlük (tmp içinde eski konumdan kalan)
	eskiKucuk := filepath.Join(tmpDir, "sess_anon_old")
	yaz(eskiKucuk, strings.Repeat("a", 77), 72*time.Hour)

	// Silinmeli: büyük oturum ama 20 günlük (tmp/sessions içinde)
	eskiBuyuk := filepath.Join(sessDir, "sess_user_old")
	yaz(eskiBuyuk, strings.Repeat("b", 512), 20*24*time.Hour)

	// Korunmalı: 77 bayt ama yeni (2 saatlik)
	yeniKucuk := filepath.Join(sessDir, "sess_anon_fresh")
	yaz(yeniKucuk, strings.Repeat("c", 77), 2*time.Hour)

	// Korunmalı: aktif büyük oturum (3 günlük)
	aktifBuyuk := filepath.Join(sessDir, "sess_user_active")
	yaz(aktifBuyuk, strings.Repeat("d", 512), 72*time.Hour)

	// Korunmalı: sess_ ile başlamayan geçici dosya
	baskaDosya := filepath.Join(tmpDir, "upload_123.tmp")
	yaz(baskaDosya, "x", 30*24*time.Hour)

	// Korunmalı: c_ dışı kullanıcı
	digerDir := filepath.Join(root, "admin", "tmp")
	_ = os.MkdirAll(digerDir, 0750)
	digerSess := filepath.Join(digerDir, "sess_admin")
	yaz(digerSess, "x", 30*24*time.Hour)

	n := oturumTemizleKoku(root, now)
	if n != 2 {
		t.Fatalf("silinen = %d, beklenen 2", n)
	}
	for _, silinmeli := range []string{eskiKucuk, eskiBuyuk} {
		if _, err := os.Stat(silinmeli); !os.IsNotExist(err) {
			t.Errorf("%s silinmeliydi", silinmeli)
		}
	}
	for _, korunmali := range []string{yeniKucuk, aktifBuyuk, baskaDosya, digerSess} {
		if _, err := os.Stat(korunmali); err != nil {
			t.Errorf("%s korunmalıydı: %v", korunmali, err)
		}
	}
}
