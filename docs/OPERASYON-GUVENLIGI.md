# SanalCP operasyon güvenliği

## Servisler ve izinler

| Bileşen | Yetki ve sınır |
|---|---|
| `sanalcp.service` | Panel; sistem kullanıcısı, kota, dosya sahipliği, güvenlik duvarı ve servisleri yönettiği için bugün root çalışır. Yetki azaltımı için önce bu işlemler ayrı bir hizmete taşınmalı ve kurulum, güncelleme ve tenant işlemleri birlikte doğrulanmalı. |
| `sanalcp-db-backup.service` | Panel DB'sini yerel MariaDB soketinden okur. Dump yolu `/var/backups/sanalcp/db`. |
| `sanalcp-recovery-check.service` | Aylık SQL tatbikatı ve yapılandırma kontrolleri. `PrivateTmp`, `ProtectSystem=full`, `ProtectHome` ve `NoNewPrivileges` etkin. |
| Kiracı uygulamaları | Kendi sistem kullanıcısıyla çalışır; limitler kiracı systemd slice'ına yazılır. |

- Gizli anahtar ve bağlantı ayarları: `/etc/sanalcp/env`, panel TLS özel anahtarı ve proxy anahtarı **0600**.
- Panel DB ve kiracı yedeği dizinleri **0700**, yedek arşivleri ve SQL çalışma dosyaları **0600**. Sahip, yedeği yazan servis hesabıdır; bu işler için root beklenir. Müşteri web dizinlerine bu modları topluca uygulamayın.
- Farklılaştırılmış izinleri kurulu sistemde `stat` ile doğrulayın. Özel mount ve ACL'ler varsa bunlar da incelenmeli.

## Yedekleme ve kurtarma

- Panel DB timer'ı günlük çalışır; betik `find -mtime +14` ile eski dump'ları budar. Son yapılandırılmış dump 36 saati geçerse kurtarma kontrolü hata verir.
- Kiracı politikaları ayrıdır: otomatik yedek sayısı varsayılan 7, manuel sayı ve gün sınırı varsayılan 0 (sınırsız). Her tenant için disk bütçesine ve kabul edilen veri kaybına uygun sınır belirleyin.
- Yerel `.sql.gz` ve `.tar.gz` dosyaları uygulama tarafından **şifrelenmez**. Üretimde şifreli disk veya şifreli yedek deposu kullanın; kurtarma anahtarını yedekten ayrı saklayın. Uzak kopyada doğrulanmış SFTP veya HTTPS S3/B2 seçin. Düz FTP, şifreleme gerektiren kullanım için uygun değildir. S3/B2 hedefinde depolama şifrelemesi ve yaşam döngüsü sağlayıcıdan doğrulanmalıdır; HTTPS yalnız taşıma katmanını kapsar.
- Aylık `sanalcp-recovery-check.timer` mevcut dump'ı geçici şemaya açar. CI, ayrı bir MariaDB servisinde örnek satırın geri geldiğini ve geçici şemanın temizlendiğini denetler. Üretim tatbikatı için dump'ı yalnız güvenilen kaynaktan alın ve tam saha kurtarmayı izole bir sunucuda ayrıca doğrulayın.
- Yayın öncesi `SHA256SUMS` imzası ve listedeki tüm dosya özetleri doğrulanır. Kurulu sunucudaki `/etc/sanalcp/release-signers` güven çapasıdır. İlk kurulumda/çapa eksikse anahtar parmak izini bağımsız kanaldan doğrulayın; arşiv içindeki anahtar tek başına yayıncı kimliğini ispatlamaz.

## Güvenlik olayları ve bildirim politikası

| Olay | Kaynak | Önerilen ilk yanıt |
|---|---|---|
| Arka arkaya başarısız giriş veya 2FA | Yönetici güvenlik olayları ekranı ve `audit_log` | Hesabı, zamanı ve kaynak IP'yi inceleyin. Olay doğrulanırsa oturumları ve ilgili API anahtarlarını ayrı ayrı iptal edin. |
| Yedek doğrulama hatası; disk/inode %80 veya %95 eşiği | Panel uyarıları, yapılandırılmış Telegram/e-posta kanalına bildirim | %80'de kapasiteyi planlayın; %95, yedek hatası veya tekrar eden hatada aynı gün müdahale edin. |
| Panel DB yedeği eskimiş veya tatbikat başarısız | `sanalcp-recovery-check.service` systemd günlüğü | Servis başarısızlığını altyapı izlemeye bağlayın; son başarılı yedeği ve bağımsız kopyayı kontrol edin. Bu sinyal için otomatik panel bildirimi doğrulanmış değildir. |
| Sürüm imzası veya dosya özeti geçersiz | CI ve güncelleme çıktısı | Yayını durdurun ve artefaktın kaynağını doğrulayın. |

Günlükte olay tipi, zaman, aktör, kaynak ve sonuç yeterlidir; kimlik başlıkları, çerezler, parola, sorgu dizisi ve yedek içeriği kaydedilmemeli. Güvenlik günlüklerine erişim yönetici ve yetkili operatörle sınırlı tutulmalı. Saklama süresini veri koruma gereksinimine göre operatör belirler; bu belge otomatik SQL silme başlatmaz.

## Kota doğrulaması

- CI, kota araçlarını kurar ve `internal/kaynaklimit`, `internal/kota`, `internal/uyari` ve `internal/appruntime` paketlerini çalıştırır. Disk/inode eşikleri ile CPU, bellek ve süreç sınırlarının şablonları birim testleriyle kapsanır.
- Dağıtım ortamında XFS/ext4 kota muhasebesi ve uygulaması ayrı ayrı doğrulanmalı. Cgroup v2 limitleri ve disk/inode kotasının gerçekten uygulandığını yalnız bir hazırlık kiracısıyla ölçün; üretim kök mount'u üzerinde test yazması yapılmamalı.
