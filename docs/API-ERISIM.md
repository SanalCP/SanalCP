# SanalCP API erişim envanteri

Panel rotalarının kaynağı [`cmd/server/main.go`](../cmd/server/main.go) ve
[`internal/eklenti/eklenti.go`](../internal/eklenti/eklenti.go).
Tablo rota seviyesindeki kontrolleri listeler. Handler içindeki sahiplik, nesne
durumu ve plan kotaları ayrıca geçerlidir; tablo bir erişim garantisi değildir.

## Rol matrisi

| Politika | Yönetici (`admin`) | Bayi (`reseller`) | Müşteri (`user`) |
|---|---|---|---|
| Oturum | Evet | Evet | Evet |
| `AdminOnly` | Evet | — | — |
| `BayiVeUstu` | Evet | Evet; kaynak sorgularında kendi kapsamı | — |
| `RequireRole(RolBayi)` | — | Evet | — |
| `MusteriScope` | Tüm domainler | Sahiplik zincirindeki domainler | Kendi domainleri; askı kontrolü uygulanır |
| `FeatureScope(özellik)` | Evet | Sahiplik | Sahiplik, askı ve plan kuralları |

Oturum, `RequireAuth` ile doğrulanmış JWT veya sahibinin güncel rolüyle çalışan
API anahtarı anlamına gelir. `DemoKapali` ayrıca demo modunda erişimi kapatır.
`GirisLimiti` giriş hızını sınırlar, kimlik doğrulamanın yerini tutmaz.
`r.Route("/api/v1", …)` altında panel IP ve hız kontrolleri uygulanır.
Üst router'a bağlanan webhook, phpMyAdmin işlemi, sağlık kontrolü ve eklenti
bundle rotaları kendi satırlarında gösterilmiştir.

## Panel dinleyicisi

406 metot/yol kaydı (eklenti vekili joker kaydı tek sayılır).

| Metot | Yol | Rota politikası |
|---|---|---|
| POST | `/api/v1/admin/backups/hepsini-yedekle` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/admin/backups/ozet` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/admin/backups/temizle` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/admin/backups/tick` | `Oturum + AdminOnly` |
| GET | `/api/v1/admin/backups/toplu-durum` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/admin/mail/queue` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/mail/queue` | `Oturum + AdminOnly` |
| GET | `/api/v1/admin/system/loglar` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/trafik/tick` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/analyze` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/import` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/remote/access-key` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/remote/discover` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/remote/host-key/scan` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/remote/host-key/trust` | `Oturum + AdminOnly` |
| GET | `/api/v1/admin/transfers/remote/jobs` | `Oturum + AdminOnly` |
| GET | `/api/v1/admin/transfers/remote/jobs/{jid}` | `Oturum + AdminOnly` |
| POST | `/api/v1/admin/transfers/remote/start` | `Oturum + AdminOnly` |
| GET | `/api/v1/altalan-goc` | `Oturum + AdminOnly` |
| POST | `/api/v1/altalan-goc` | `Oturum + AdminOnly` |
| GET | `/api/v1/apps/tumu` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/audit` | `Oturum + AdminOnly` |
| GET | `/api/v1/audit/eylemler` | `Oturum + AdminOnly` |
| POST | `/api/v1/auth/cikis` | `Panel oturumu yok` |
| POST | `/api/v1/auth/login` | `Panel oturumu yok + GirisLimiti` |
| GET | `/api/v1/bayi-paketleri` | `Oturum + AdminOnly` |
| POST | `/api/v1/bayi-paketleri` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/bayi-paketleri/{id}` | `Oturum + AdminOnly` |
| GET | `/api/v1/bayi-paketleri/{id}` | `Oturum + AdminOnly` |
| PUT | `/api/v1/bayi-paketleri/{id}` | `Oturum + AdminOnly` |
| GET | `/api/v1/bayi/nameserver` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/bayi/nameserver` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/bayi/ozet` | `Oturum + RequireRole(RolBayi)` |
| GET | `/api/v1/cloudflare` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/cloudflare/token` | `Oturum + AdminOnly` |
| PUT | `/api/v1/cloudflare/token` | `Oturum + AdminOnly` |
| GET | `/api/v1/customers` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/customers` | `Oturum + BayiVeUstu` |
| DELETE | `/api/v1/customers/{id}` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/customers/{id}` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/dashboard-duzen` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/dashboard-duzen` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/databases/{dbId}/pma-token` | `Oturum + veritabanı sahipliği (handler)` |
| DELETE | `/api/v1/databases/{dbid}` | `Oturum + veritabanı sahipliği (handler)` |
| PUT | `/api/v1/databases/{dbid}/password` | `Oturum + veritabanı sahipliği (handler)` |
| GET | `/api/v1/dns-template` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/dns-template` | `Oturum + AdminOnly` |
| POST | `/api/v1/dns/nameserver-tasi` | `Oturum + AdminOnly` |
| GET | `/api/v1/domains` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/domains` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/domains/toplu/durum` | `Oturum + AdminOnly` |
| POST | `/api/v1/domains/toplu/sahip` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/domains/{id}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/antivirus` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/antivirus/imza-guncelle` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/antivirus/istisna` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/antivirus/istisna/{bid}` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/antivirus/karantina` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/antivirus/karantina-geri-al` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/antivirus/tara` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/antivirus/tara/{sid}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/app-runtime` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/app-runtime` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/app-runtime/dependencies` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/app-runtime/logs` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/app-runtime/{action}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/apps` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/apps/turler` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/apps/{tur}` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/apps/{tur}/guncelle` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/apps/{tur}/kur` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/askidan-al` | `Oturum + AdminOnly` |
| POST | `/api/v1/domains/{id}/askiya-al` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/domains/{id}/backup-destination` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backup-destination` | `Oturum + FeatureScope("backups")` |
| PUT | `/api/v1/domains/{id}/backup-destination` | `Oturum + FeatureScope("backups")` |
| POST | `/api/v1/domains/{id}/backup-destination/test` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backup-restore-jobs/active` | `Oturum + FeatureScope("backups")` |
| DELETE | `/api/v1/domains/{id}/backup-restore-jobs/{jid}` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backup-restore-jobs/{jid}` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backup-schedule` | `Oturum + FeatureScope("backups")` |
| PUT | `/api/v1/domains/{id}/backup-schedule` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backups` | `Oturum + FeatureScope("backups")` |
| POST | `/api/v1/domains/{id}/backups` | `Oturum + FeatureScope("backups")` |
| DELETE | `/api/v1/domains/{id}/backups/{bid}` | `Oturum + FeatureScope("backups")` |
| POST | `/api/v1/domains/{id}/backups/{bid}/dogrula` | `Oturum + FeatureScope("backups")` |
| POST | `/api/v1/domains/{id}/backups/{bid}/geriyukle` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/backups/{bid}/indir` | `Oturum + FeatureScope("backups")` |
| GET | `/api/v1/domains/{id}/cloudflare` | `Oturum + FeatureScope("dns")` |
| DELETE | `/api/v1/domains/{id}/cloudflare/connect` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/cloudflare/connect` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/cloudflare/purge` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/cloudflare/records` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/cloudflare/records` | `Oturum + FeatureScope("dns")` |
| DELETE | `/api/v1/domains/{id}/cloudflare/records/{rid}` | `Oturum + FeatureScope("dns")` |
| PUT | `/api/v1/domains/{id}/cloudflare/records/{rid}` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/composer` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/composer` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/cron` | `Oturum + FeatureScope("cron")` |
| POST | `/api/v1/domains/{id}/cron` | `Oturum + FeatureScope("cron")` |
| DELETE | `/api/v1/domains/{id}/cron/{idx}` | `Oturum + FeatureScope("cron")` |
| GET | `/api/v1/domains/{id}/databases` | `Oturum + FeatureScope("databases")` |
| POST | `/api/v1/domains/{id}/databases` | `Oturum + FeatureScope("databases")` |
| GET | `/api/v1/domains/{id}/databases/{dbAdi}` | `Oturum + FeatureScope("databases")` |
| POST | `/api/v1/domains/{id}/databases/{dbAdi}/geri-yukle` | `Oturum + FeatureScope("databases")` |
| PUT | `/api/v1/domains/{id}/databases/{dbAdi}/isim` | `Oturum + FeatureScope("databases")` |
| POST | `/api/v1/domains/{id}/databases/{dbAdi}/kullanicilar` | `Oturum + FeatureScope("databases")` |
| DELETE | `/api/v1/domains/{id}/databases/{dbAdi}/kullanicilar/{dbid}` | `Oturum + FeatureScope("databases")` |
| POST | `/api/v1/domains/{id}/databases/{dbAdi}/onar` | `Oturum + FeatureScope("databases")` |
| POST | `/api/v1/domains/{id}/databases/{dbAdi}/optimize` | `Oturum + FeatureScope("databases")` |
| GET | `/api/v1/domains/{id}/databases/{dbAdi}/yedek` | `Oturum + FeatureScope("databases"), DemoKapali` |
| POST | `/api/v1/domains/{id}/disk-hesapla` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/dns` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/dns` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/dns/dnssec` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/dns/dnssec` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/dns/dogrula` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/dns/sablon` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/dns/soa` | `Oturum + FeatureScope("dns")` |
| PUT | `/api/v1/domains/{id}/dns/soa` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/dns/toplu-durum` | `Oturum + FeatureScope("dns")` |
| POST | `/api/v1/domains/{id}/dns/toplu-sil` | `Oturum + FeatureScope("dns")` |
| DELETE | `/api/v1/domains/{id}/dns/{rid}` | `Oturum + FeatureScope("dns")` |
| PUT | `/api/v1/domains/{id}/dns/{rid}` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/ek` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ek` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/ek/{ekid}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/features` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/files` | `Oturum + FeatureScope("files")` |
| GET | `/api/v1/domains/{id}/files` | `Oturum + FeatureScope("files")` |
| GET | `/api/v1/domains/{id}/files/ara` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/archive` | `Oturum + FeatureScope("files")` |
| GET | `/api/v1/domains/{id}/files/boyut` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/chmod` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/copy` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/extract` | `Oturum + FeatureScope("files")` |
| GET | `/api/v1/domains/{id}/files/indir` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/izin-sifirla` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/mkdir` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/move` | `Oturum + FeatureScope("files")` |
| GET | `/api/v1/domains/{id}/files/oku` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/rename` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/upload` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/yaz` | `Oturum + FeatureScope("files")` |
| POST | `/api/v1/domains/{id}/files/yeni-dosya` | `Oturum + FeatureScope("files")` |
| PUT | `/api/v1/domains/{id}/ftp/password` | `Oturum + FeatureScope("ftp")` |
| DELETE | `/api/v1/domains/{id}/git` | `Oturum + FeatureScope("git")` |
| GET | `/api/v1/domains/{id}/git` | `Oturum + FeatureScope("git")` |
| POST | `/api/v1/domains/{id}/git` | `Oturum + FeatureScope("git")` |
| POST | `/api/v1/domains/{id}/git/klonla` | `Oturum + FeatureScope("git")` |
| POST | `/api/v1/domains/{id}/git/pull` | `Oturum + FeatureScope("git")` |
| DELETE | `/api/v1/domains/{id}/github` | `Oturum + FeatureScope("git")` |
| GET | `/api/v1/domains/{id}/github` | `Oturum + FeatureScope("git")` |
| GET | `/api/v1/domains/{id}/github/branches` | `Oturum + FeatureScope("git")` |
| POST | `/api/v1/domains/{id}/github/connect` | `Oturum + FeatureScope("git")` |
| GET | `/api/v1/domains/{id}/github/repos` | `Oturum + FeatureScope("git")` |
| POST | `/api/v1/domains/{id}/github/use` | `Oturum + FeatureScope("git")` |
| GET | `/api/v1/domains/{id}/health` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/hotlink` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/hotlink` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ice-aktarim/arsiv` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ice-aktarim/arsiv-uygula` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ice-aktarim/config` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ice-aktarim/isler` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ice-aktarim/isler/{jid}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ice-aktarim/saglik` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ice-aktarim/sql` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ip-kurallari` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ip-kurallari` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/ip-kurallari/mod` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/ip-kurallari/{kid}` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/istatistik` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/kaynak` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/kopya` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/kopya` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/kopya` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/kopya/canliya-gonder` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/koruma` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/koruma` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/koruma/{kid}` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/laravel/artisan` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/laravel/bakim` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/laravel/composer` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/laravel/deploy` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/laravel/discover` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/laravel/durum` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/laravel/env` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/laravel/env` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/laravel/jobs` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/laravel/jobs/{jid}` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/laravel/queue` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/laravel/scheduler` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/logs` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/logs/canli` | `Oturum + MusteriScope, DemoKapali` |
| GET | `/api/v1/domains/{id}/logs/oku` | `Oturum + MusteriScope, DemoKapali` |
| GET | `/api/v1/domains/{id}/mail` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/aliases` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail/aliases` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/aliases/{aid}` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail/aliases/{aid}/durum` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/deliveries` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/deliveries/{deliveryID}` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/durum` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/etkinlestir` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail/etkinlestir` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/filters` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail/filters` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/filters/{fid}` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/hizmet` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/spam` | `Oturum + FeatureScope("mail")` |
| PUT | `/api/v1/domains/{id}/mail/spam` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/{mid}` | `Oturum + FeatureScope("mail")` |
| DELETE | `/api/v1/domains/{id}/mail/{mid}/autoresponder` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/{mid}/autoresponder` | `Oturum + FeatureScope("mail")` |
| PUT | `/api/v1/domains/{id}/mail/{mid}/autoresponder` | `Oturum + FeatureScope("mail")` |
| POST | `/api/v1/domains/{id}/mail/{mid}/durum` | `Oturum + FeatureScope("mail")` |
| PUT | `/api/v1/domains/{id}/mail/{mid}/parola` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/{mid}/parola-reveal/{token}` | `Oturum + FeatureScope("mail")` |
| PUT | `/api/v1/domains/{id}/mail/{mid}/quota` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/mail/{mid}/send-limits` | `Oturum + FeatureScope("mail")` |
| PUT | `/api/v1/domains/{id}/mail/{mid}/send-limits` | `Oturum + FeatureScope("mail")` |
| GET | `/api/v1/domains/{id}/nameserver` | `Oturum + FeatureScope("dns")` |
| GET | `/api/v1/domains/{id}/nginx-settings` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/nginx-settings` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/nginx-settings/olc` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/performans` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/php` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/php-settings` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/php-settings` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/php/debug-log` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/php/debug-log` | `Oturum + MusteriScope, DemoKapali` |
| PUT | `/api/v1/domains/{id}/plan` | `Oturum + AdminOnly` |
| GET | `/api/v1/domains/{id}/plan-islemleri/{jid}` | `Oturum + AdminOnly` |
| POST | `/api/v1/domains/{id}/prestashop/bakim` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/prestashop/cache-temizle` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/prestashop/durum` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/prestashop/kurtarma-noktasi` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/prestashop/loglar` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/rate-limit` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/rate-limit` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/redis` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/redis` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/redis` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/reverse-proxy` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/reverse-proxy` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ssh` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/ssh` | `Oturum + AdminOnly` |
| PUT | `/api/v1/domains/{id}/ssh/anahtar` | `Oturum + AdminOnly` |
| POST | `/api/v1/domains/{id}/ssh/anahtar-uret` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/domains/{id}/ssl` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/ssl` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/ssl/issue` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/vhost-ozel` | `Oturum + AdminOnly` |
| PUT | `/api/v1/domains/{id}/vhost-ozel` | `Oturum + AdminOnly` |
| GET | `/api/v1/domains/{id}/waf` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/waf` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/web-backend` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/web-backend` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/wordpress` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/wordpress` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/arac` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/wordpress/durum` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/eklenti` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/wordpress/eklentiler` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/guncelle` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/kullanici-parola` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/wordpress/kullanicilar` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/onar` | `Oturum + MusteriScope` |
| POST | `/api/v1/domains/{id}/wordpress/tema` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/wordpress/temalar` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/www-yonlendir` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/www-yonlendir` | `Oturum + MusteriScope` |
| DELETE | `/api/v1/domains/{id}/yonlendirme` | `Oturum + MusteriScope` |
| GET | `/api/v1/domains/{id}/yonlendirme` | `Oturum + MusteriScope` |
| PUT | `/api/v1/domains/{id}/yonlendirme` | `Oturum + MusteriScope` |
| GET | `/api/v1/eklenti-bundle/{ad}/app.js` | `Oturum + BayiVeUstu` |
| TÜMÜ | `/api/v1/eklenti/{ad}/*` | `Oturum + AdminOnly` |
| GET | `/api/v1/eklentiler` | `Oturum + AdminOnly` |
| GET | `/api/v1/firewall` | `Oturum + AdminOnly` |
| POST | `/api/v1/firewall` | `Oturum + AdminOnly` |
| GET | `/api/v1/firewall/otoban` | `Oturum + AdminOnly` |
| PUT | `/api/v1/firewall/otoban` | `Oturum + AdminOnly` |
| POST | `/api/v1/firewall/otoban/temizle` | `Oturum + AdminOnly` |
| POST | `/api/v1/firewall/sablon` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/firewall/{id}` | `Oturum + AdminOnly` |
| POST | `/api/v1/firewall/{id}/durum` | `Oturum + AdminOnly` |
| GET | `/api/v1/genel/dns` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/genel/mail` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/genel/ssl` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/genel/veritabanlari` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/git-webhook/{secret}` | `Webhook sırrı ve HMAC (handler)` |
| GET | `/api/v1/guvenlik-bildirimleri` | `Oturum + AdminOnly` |
| GET | `/api/v1/guvenlik-bildirimleri/ozet` | `Oturum + AdminOnly` |
| PUT | `/api/v1/guvenlik-bildirimleri/{id}` | `Oturum + AdminOnly` |
| POST | `/api/v1/internal/pma-redeem` | `Yerel phpMyAdmin kimliği (handler); Nginx dış erişimi reddeder` |
| DELETE | `/api/v1/islemler` | `Oturum + AdminOnly` |
| GET | `/api/v1/islemler` | `Oturum + AdminOnly` |
| GET | `/api/v1/islemler/ozet` | `Oturum + AdminOnly` |
| GET | `/api/v1/mail/deliveries` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/mail/deliveries/{deliveryID}` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/me` | `Oturum` |
| PUT | `/api/v1/me` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/me/2fa/disable` | `Oturum` |
| POST | `/api/v1/me/2fa/enable` | `Oturum` |
| GET | `/api/v1/me/2fa/setup` | `Oturum` |
| GET | `/api/v1/me/api-tokenlari` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/me/api-tokenlari` | `Oturum + BayiVeUstu` |
| DELETE | `/api/v1/me/api-tokenlari/{id}` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/me/parola` | `Oturum` |
| POST | `/api/v1/musteri/login` | `Panel oturumu yok + GirisLimiti` |
| GET | `/api/v1/nameserver` | `Oturum + AdminOnly` |
| PUT | `/api/v1/nameserver` | `Oturum + AdminOnly` |
| GET | `/api/v1/paketler` | `Oturum + AdminOnly` |
| GET | `/api/v1/paketler/bilgi` | `Oturum + AdminOnly` |
| GET | `/api/v1/paketler/durum` | `Oturum + AdminOnly` |
| POST | `/api/v1/paketler/guncelle` | `Oturum + AdminOnly` |
| POST | `/api/v1/paketler/kaldir` | `Oturum + AdminOnly` |
| POST | `/api/v1/paketler/kur` | `Oturum + AdminOnly` |
| GET | `/api/v1/paketler/kurulu` | `Oturum + AdminOnly` |
| GET | `/api/v1/php-extensions` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/php-extensions/ioncube-kaldir` | `Oturum + AdminOnly` |
| POST | `/api/v1/php-extensions/ioncube-kur` | `Oturum + AdminOnly` |
| POST | `/api/v1/php-extensions/pecl-install` | `Oturum + AdminOnly` |
| POST | `/api/v1/php-extensions/pecl-uninstall` | `Oturum + AdminOnly` |
| PUT | `/api/v1/php-extensions/toggle` | `Oturum + AdminOnly` |
| GET | `/api/v1/php-surumler` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/php-surumler/kaldir` | `Oturum + AdminOnly` |
| POST | `/api/v1/php-surumler/kur` | `Oturum + AdminOnly` |
| GET | `/api/v1/php/versions` | `Oturum` |
| GET | `/api/v1/plans` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/plans` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/plans/{id}` | `Oturum + AdminOnly` |
| GET | `/api/v1/plans/{id}` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/plans/{id}` | `Oturum + AdminOnly` |
| GET | `/api/v1/plans/{id}/domains` | `Oturum + AdminOnly` |
| GET | `/api/v1/public/dil` | `Panel oturumu yok` |
| GET | `/api/v1/system/bakim/depolama` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/bakim/depolama` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/dns` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/bakim/dns` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/bakim/dns/test` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/guvenlik` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/bakim/guvenlik` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/journal` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/bakim/journal` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/bakim/journal/temizle` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/kimlik-dns` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/reboot` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/bakim/swap` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/bakim/swap` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/cve` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/cve/guncelle` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/cve/log` | `Oturum + AdminOnly, DemoKapali` |
| GET | `/api/v1/system/guncelleme` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/system/guncelleme/baslat` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/guncelleme/log` | `Oturum + AdminOnly, DemoKapali` |
| GET | `/api/v1/system/guncelleme/on-kontrol` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/hostname` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/hostname` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/kapat` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/kernelcare` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/kernelcare/yamala` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/load-history` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/system/optimize` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/system/optimize/baslat` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/optimize/log` | `Oturum + AdminOnly, DemoKapali` |
| GET | `/api/v1/system/oturum-bosta` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/oturum-bosta` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/panel-dil` | `Oturum + AdminOnly` |
| DELETE | `/api/v1/system/panel-domain` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/panel-domain` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/panel-domain` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/panel-erisim` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/panel-erisim` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/panel-erisim/gecici` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/panel-hiz-limiti` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/panel-hiz-limiti` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/processes` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/reboot` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/root-girisi` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/root-girisi` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/saat` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/saat` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/servis-islem` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/servisler` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/system/ssh-guvenlik` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/surum` | `Oturum` |
| GET | `/api/v1/system/surum-kontrol` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/system/surum-kontrol/yenile` | `Oturum + AdminOnly` |
| GET | `/api/v1/system/usage` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/system/uyari-bildirim` | `Oturum + AdminOnly` |
| PUT | `/api/v1/system/uyari-bildirim` | `Oturum + AdminOnly` |
| POST | `/api/v1/system/uyari-bildirim/test` | `Oturum + AdminOnly` |
| GET | `/api/v1/users` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/users` | `Oturum + BayiVeUstu` |
| DELETE | `/api/v1/users/{id}` | `Oturum + BayiVeUstu` |
| PUT | `/api/v1/users/{id}` | `Oturum + BayiVeUstu` |
| POST | `/api/v1/users/{id}/durum` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/users/{id}/limitler` | `Oturum + AdminOnly` |
| PUT | `/api/v1/users/{id}/limitler` | `Oturum + AdminOnly` |
| POST | `/api/v1/users/{id}/parola` | `Oturum + BayiVeUstu` |
| GET | `/api/v1/wordpress/tumu` | `Oturum + BayiVeUstu` |
| GET | `/healthz` | `Panel oturumu yok` |

## Yerel CLI dinleyicisi

Varsayılan adres `127.0.0.1:8090`. Kaynak: [`internal/cliapi/router.go`](../internal/cliapi/router.go).

| Metot | Yol | Politika |
|---|---|---|
| GET | `/db/export` | Site CLI anahtarı ve kendi veritabanı |
| POST | `/db/import` | Site CLI anahtarı ve kendi veritabanı |
| POST | `/cache/purge` | Site CLI anahtarı ve kendi sitesi |
| TÜMÜ | `/metrics` | Varsayılan loopback sınırı; CLI anahtarı gerekmez |
