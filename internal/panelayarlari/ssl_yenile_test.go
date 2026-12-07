package panelayarlari

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcmeLogEtkinlestirYol(t *testing.T) {
	p := filepath.Join(t.TempDir(), "account.conf")
	if err := os.WriteFile(p, []byte("ACCOUNT_EMAIL=''\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := acmeLogEtkinlestirYol(p); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "LOG_FILE='/root/.acme.sh/acme.sh.log'") {
		t.Fatalf("LOG_FILE eklenmemiş:\n%s", s)
	}
	if !strings.Contains(s, "LOG_LEVEL='1'") {
		t.Fatalf("LOG_LEVEL eklenmemiş:\n%s", s)
	}
	// İdempotentlik: ikinci çağrı tekrar satır eklememeli.
	if err := acmeLogEtkinlestirYol(p); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(p)
	if string(b2) != s {
		t.Fatalf("idempotent değil:\nönce:\n%s\nsonra:\n%s", s, string(b2))
	}
}
