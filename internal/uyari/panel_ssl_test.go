package uyari

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestPanelSSLKontrolUyariVeTekrarOnleme(t *testing.T) {
	panelSSLMu.Lock()
	panelSSLDurum = ""
	panelSSLHata = ""
	panelSSLMu.Unlock()

	k := yeniTur(t)
	k.ayar(t, 1)
	k.mock.ExpectQuery("SELECT ozel_domain, ssl_durum").WillReturnRows(
		sqlmock.NewRows([]string{"ozel_domain", "ssl_durum", "ssl_bitis", "ssl_hata"}).
			AddRow("cloud.sanalcp.com", "aktif", testSimdi.AddDate(0, 0, 10).Format("2006-01-02"), ""))

	if err := PanelSSLKontrol(context.Background(), k.db, k.g, testSimdi); err != nil {
		t.Fatal(err)
	}
	if len(k.metinler) != 1 || !strings.Contains(k.metinler[0], "cloud.sanalcp.com") || !strings.Contains(k.metinler[0], "🟡") {
		t.Fatalf("10 gün kala panel SSL uyarısı bekleniyordu: %q", k.metinler)
	}

	// Aynı durumda tekrar bildirim gitmemeli.
	k.ayar(t, 1)
	k.mock.ExpectQuery("SELECT ozel_domain, ssl_durum").WillReturnRows(
		sqlmock.NewRows([]string{"ozel_domain", "ssl_durum", "ssl_bitis", "ssl_hata"}).
			AddRow("cloud.sanalcp.com", "aktif", testSimdi.AddDate(0, 0, 10).Format("2006-01-02"), ""))
	if err := PanelSSLKontrol(context.Background(), k.db, k.g, testSimdi); err != nil {
		t.Fatal(err)
	}
	if len(k.metinler) != 1 {
		t.Fatalf("aynı durumda ikinci bildirim gitmemeli: %q", k.metinler)
	}
}
