package panelayarlari

import (
	"strings"
	"testing"
)

func TestPanelDomainVhostSablonACME(t *testing.T) {
	out := renderPanelDomainVhost("cloud.sanalcp.com")

	if !strings.Contains(out, "location /.well-known/acme-challenge/") {
		t.Fatalf("ACME location eksik:\n%s", out)
	}
	if !strings.Contains(out, "root /var/www/_acme;") {
		t.Fatalf("ACME webroot eksik:\n%s", out)
	}
	if !strings.Contains(out, "location / {\n        return 301 https://$host$request_uri;\n    }") {
		t.Fatalf("HTTPS yönlendirmesi location / içinde olmalı:\n%s", out)
	}
	if !panelDomainVhostGuncelMi(out) {
		t.Fatalf("güncel şablon panelDomainVhostGuncelMi=false döndü")
	}
	if panelDomainVhostGuncelMi(strings.Replace(out, "access_log off;", "", 1)) {
		t.Fatal("erişim günlüğü açık şablon güncel sayılmamalı")
	}
}

func TestPanelDomainVhostGuncelMiEskiSablon(t *testing.T) {
	eskiACMEsiz := `server {
    listen 80;
    server_name cloud.sanalcp.com;
    return 301 https://$host$request_uri;
}
server {
    listen 443 ssl http2;
    proxy_set_header X-SanalCP-Istemci $remote_addr;
}`
	if panelDomainVhostGuncelMi(eskiACMEsiz) {
		t.Fatalf("ACME location eksik eski şablon güncel sayılmamalı")
	}
}
