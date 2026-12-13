# Threat model: SanalCP
<!-- threat-model-format: 1 -->

Sahip doğrulamasını bekleyen taslak. `(assumed)` işareti, kaynak koddan kesinleştirilemeyen beklentileri gösterir.

## System

SanalCP, çok kiracılı bir web barındırma kontrol panelidir. React arayüzü ve Go API'si Nginx üzerinden sunulur; MariaDB hesap ve kaynak sahipliğini saklar. Panel, işletim sistemi kullanıcıları ile web, DNS, posta, veritabanı ve yedekleme hizmetlerini yönetir. CLI API varsayılan olarak loopback'tedir. Üretimde doğrudan Go dinleyicisine dış erişimin ağ katmanında kapalı olduğu varsayılır `(assumed)`.

## Principals

- P1 İnternet istemcisi: HTTP girdileri, giriş denemeleri ve webhook çağrıları; doğrulanana kadar panel yetkisi yoktur.
- P2 Müşteri: kendi hesabı, bağlı sitelerin girdileri ve izin verilen site işlemleri.
- P3 Bayi: kendi müşterileri ve siteleri, izin verilen sunucu özetleri ve kendi API anahtarları.
- P4 Yönetici/operatör: sunucu geneli yönetim ve yayın kararları.
- P5 Yerel site kullanıcısı: kendi dosyaları, süreçleri ve CLI anahtarı.
- P6 Altyapı ve entegrasyonlar: Nginx, yerel phpMyAdmin, eklentiler ve yayın sistemi; her biri yalnız kendisine ayrılan kimliğe ve göreve güvenilir.

## Assets

- A1 Panel kimlikleri, JWT imza anahtarı, TOTP sırları ve API anahtarları.
- A2 Müşterilerin dosyaları, posta kutuları, veritabanları, yedekleri ve erişim bilgileri.
- A3 Ana makine, ayrıcalıklı servis ayarları ve dağıtım artefaktları.
- A4 Sahiplik kayıtları, hizmet kullanılabilirliği ve güvenlik günlükleri.

## Wanted

- W1 Müşteri veya bayinin başka bir kiracının kaydına, dosyasına ya da yedeğine erişmesi. Where: S1, S2, S3. `(assumed)`
- W2 Oturum, API anahtarı veya yerel kimlikle yetki sınırının aşılması. Where: S1, S3. `(assumed)`
- W3 Kiracı girdisinin host servisleri veya ayrıcalıklı dosyaları etkilemesi. Where: S2. `(assumed)`
- W4 Dağıtım artefaktının bütünlüğünün veya yayın kontrolünün kaybı. Where: S4. `(assumed)`
- W5 Kimlik bilgilerinin yanıt önbelleğine veya panel erişim günlüğüne yazılması. Where: S1. `(assumed)`

## Not wanted

Sahip tarafından henüz kapsam dışı sınıf belirtilmedi.

## Validation

- V1 Her değerlendirmede rolü, hedef kaynağı, ilgili yetki kontrolünü ve gözlenen sonucu belirtin.
- V2 Regresyonları sahte hesaplar, geçici dizinler ve ağdan yalıtılmış testlerle doğrulayın. Dağıtım topolojisini üretim yapılandırmasıyla ayrıca doğrulayın.

## Surfaces

### S1 Panel API ve tarayıcı
- paths: `cmd/server/**`, `internal/auth/**`, `internal/middleware/**`, `internal/users/**`, `internal/nginxconf/**`, `internal/panelayarlari/**`, `frontend/src/**`
- reached by: P1, P2, P3, P4, P6
- input: HTTP istekleri, JWT çerezi, API anahtarı, rol ve kaynak seçimi.
- invariants:
  - I1 Oturum kabulünde imza, yayıncı, son kullanma, güncel rol, hesap durumu ve oturum sürümü doğrulanır. Enforced: `internal/auth/jwt.go` `Parse`, `internal/middleware/auth.go` `RequireAuth`.
  - I2 Bayi ve müşteri domain erişimi sahipliğe tabidir; müşterinin özellik gerektiren işlemleri ayrıca plan iznine tabidir. Enforced: `internal/middleware/auth.go` `MusteriScope`, `internal/middleware/features.go` `FeatureScope`.
  - I3 Çerezli değişiklik isteklerinde kaynak kontrolü uygulanır. Enforced: `internal/middleware/csrf.go` `CSRFKoruma`.
- sinks: hesaplar, veritabanı, hizmet yönetimi, eklenti vekili.

### S2 Kiracı dosyaları ve arşivler
- paths: `internal/files/**`, `internal/archivex/**`, `internal/backups/**`, `internal/provisioner/**`
- reached by: P2, P3, P4, P5
- input: dosya adı ve baytları, arşiv üyeleri, kiracı dizinleri.
- invariants:
  - I4 Arşiv üyeleri açmadan önce denetlenir; çıkarıcı kiracı işletim sistemi kimliğiyle çalışır. Enforced: `internal/archivex/archivex.go` `GuvenliCikarStrip`.
- sinks: dosya sistemi, çıkarma süreçleri, yedek geri yükleme.

### S3 Yerel hizmetler
- paths: `internal/cliapi/**`, `internal/pma/**`, `internal/eklenti/**`, `internal/config/**`
- reached by: P4, P5, P6
- input: yerel CLI istekleri, tek kullanımlık phpMyAdmin anahtarı, eklenti istekleri.
- invariants:
  - I5 CLI rotaları site anahtarı ister. Enforced: `internal/cliapi/router.go` `Routes`, `internal/cliapi/middleware.go` `RequireToken`.
- sinks: veritabanı işlemleri ve eklenti Unix soketleri.

### S4 Kurulum ve yayın
- paths: `.github/workflows/**`, `scripts/package-release.sh`, `assets/**`, `install.sh`, `sanalcp-install.sh`
- reached by: P4, P6
- input: Git commit'leri ve etiketleri, derlemeler ve sürüm arşivleri.
- invariants:
  - I6 Yayın işi yalnız güvenlik taramasının doğruladığı commit'i kabul eder. Enforced: `.github/workflows/security.yml`, `.github/workflows/github-release.yml`, `.github/workflows/release.yml`.
- sinks: GitHub sürüm kayıtları ve kurulum betiğinin dağıtımı.

## Global invariants

- G1 API erişimi varsayılan olarak rol, hesap durumu ve ilgili kaynak kapsamı üzerinden değerlendirilir. Enforced: `internal/middleware/auth.go`. Rota politikaları: `docs/API-ERISIM.md`.
