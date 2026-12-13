# Değişiklik Günlüğü

Bu dosya SanalCP'nin sürüm geçmişini özetler. Ayrıntı için `git log`'a bakabilirsiniz.

Sürümleme `BÜYÜK.KÜÇÜK.YAMA` biçimindedir. Panel **1.0 öncesi (beta)** olduğu için
`0.x` serisinde küçük sürümler arasında davranış değişikliği olabilir; her sürüm
`sanalcp-update` ile güvenli (yedekli + geri dönüşlü) şekilde uygulanır.

Panelin kurulu sürümünü `Sunucu Ayarları → Panel Güncellemesi` ekranından veya
sayfa altbilgisinden görebilirsiniz.

---

## 0.9.x — Lisans numarası

**0.9.97** (2026-12-13) — Panel güvenliği, imzalı yayın ve kurtarma kontrolleri

- **Bağımlılıklar:** Go 1.26.12, go-chi, x/crypto ve frontend derleme/test
  araçları güncellendi.
- **Panel güvenliği:** JWT'lerde son kullanma zorunlu. Yeni API anahtarları
  varsayılan 90 gün geçerli; mevcut anahtarların süreleri korunuyor.
  Anahtar ve 2FA kurulum yanıtları önbelleğe alınmıyor.
- **Erişim ve günlükler:** API rol/kapsam envanteri eklendi. Panel CSP'si
  web worker'larını kapatıyor; erişim günlüğü URL, sorgu ve Referer tutmuyor.
- **Yayın ve kurtarma:** Otomatik bağımlılık taraması, Dependabot, yayın
  öncesi imza ve bütünlük kontrolleri ile izole MariaDB kurtarma testi eklendi.

**0.9.96** (2026-12-07) — Panel ACME, PHP oturum temizliği, monitör çerezleri ve kota uyarıları

- **Panel alan adı ACME doğrulaması düzeltildi.** `_panel_domain.conf` 80 portu bloğuna
  `/.well-known/acme-challenge/` istisnası eklendi; mevcut kurulumlar açılışta otomatik onarılır.
- **Sertifika yenileme izlenebilirliği ve uyarıları eklendi.** `acme.sh` için kalıcı log
  (`/root/.acme.sh/acme.sh.log`) açıldı; panel özel alan adı için 12 saatlik yenileme
  güvenlik ağı, 14/3 gün kalan süre uyarıları ve Telegram/e-posta + arayüz hata bildirimi eklendi.
- **PHP oturum birikimi ve klasör izolasyonu çözüldü.** Oturumlar `/home/<tenant>/tmp/sessions`
  altına ayrıldı, tüm havuz şablonlarında `session.gc_probability=1` etkinleştirildi ve
  6 saatte bir çalışan arka plan oturum temizleyicisi eklendi.
- **`SanalCP-Monitor` artık yeni oturum açtırmıyor.** Host bazlı kalıcı cookie jar ile
  `PHPSESSID` yeniden kullanılır; önce `HEAD` denenir, `405`/`501` durumunda `GET`'e düşülür.
- **Disk ve inode kota uyarıları eklendi.** `%80` (uyarı) ve `%95` (kritik) eşiklerinde
  Telegram/e-posta bildirimi ve kaynak kartında uyarı bandı gösterilir.
- **nginx HTTP/2, PHP-FPM `max_children` ve `.conf.bak` temizliği.** nginx ≥ 1.25.1 için
  `http2 on;` direktifi kullanılır, varsayılan/Başlangıç `pm.max_children` alt sınırı `4 → 8`
  yükseltildi ve geçiş sonrası eski `pool.d/<sk>.conf.bak` artıkları temizlenir.
- **Release imza anahtarı yenilendi** (`SHA256:IKIcNNghiQZtsMpbfuG6bsgRKFw2QSrPJNIpXQAayCQ`).
  Mevcut kurulu sunucularda güncelleme öncesi `/etc/sanalcp/release-signers` dosyası
  yeni açık anahtarla güncellenmelidir.

**0.9.95** (2026-11-14) — Kurulum hata görünürlüğü

- **RHEL ailesinde `dnf install` hatası artık görünür.** Kurulum betiğinin ortak
  `pkg_kur` yardımcısı dnf çıktısını `/dev/null`'a atıyordu; eksik paket adı,
  bağımlılık çatışması veya depo hatası olduğunda kurulum yalnızca "base package
  install" deyip duruyordu. Hata olursa dnf'in kendi mesajının son 25 satırı
  stderr'e basılır ve dönüş kodu korunur. Debian davranışı değişmedi.

**0.9.94** (2026-11-14) — Go 1.26.11 (net/http güvenlik yaması)

- **Go standart kütüphanesi açığı kapatıldı (GO-2026-6859).** `net/http`'deki
  `MaxBytesReader` başlık yarışı HTTP/1 sunucusunun çökmesine yol açabiliyordu;
  govulncheck CI taraması bunu 0.9.92/0.9.93 üzerinde yakaladı. Panel artık
  Go 1.26.11 ile derleniyor; `scripts/package-release.sh` en az 1.26.11 ister.

**0.9.93** (2026-11-14) — Paketler sayfasında "dpkg was interrupted" hatası

- **Debian'da paket kurulumu yarıda kesilince sonraki tüm kurulumlar kilitleniyordu.**
  Paketler sayfası apt/dpkg'yi HTTP isteğinin context'iyle çalıştırıyordu;
  tarayıcı sekmesi kapanınca ya da proxy bağlantıyı kesince apt'ye SIGTERM gidiyor,
  dpkg yarıda kalıyor ve her sonraki kurulum
  `dpkg was interrupted, you must manually run 'dpkg --configure -a'` ile
  reddediliyordu. Kur / Kaldır / Güncelle artık istekten bağımsız çalışır
  (zaman aşımı korunur) ve kurulumdan önce yarım kalmış dpkg durumu
  `dpkg --configure -a` ile otomatik onarılır.

**0.9.92** (2026-11-14) — AlmaLinux kurulum düzeltmesi

- **Kurulum "base package install" adımında duruyordu.** Betik RHEL ailesinde
  EPEL'de artık bulunmayan `clamav-update` paketini istiyordu; `dnf` tek eksik
  paket yüzünden tüm işlemi iptal ediyordu. ClamAV imza güncelleyicisi artık
  `clamav-freshclam` paketiyle kuruluyor (AlmaLinux/Rocky 9 ve 10).

**0.9.91** (2026-11-02) — phpMyAdmin tek kullanımlık giriş

- **Saat dilimi düzeltmesi.** Token süresi artık MariaDB saatiyle oluşturulur
  ve kontrol edilir. Go sürücüsü UTC, MariaDB oturumu UTC+3 olduğunda yeni
  token'ın hemen silinmesine yol açan hata giderildi. İki dakikalık süre,
  atomik tek kullanım ve tüketilen parolanın temizlenmesi korundu.
- **Regresyon testi.** Gerçek MariaDB üzerinde UTC ve UTC+3 için oluşturma,
  temizlik, süre aşımı, yetkilendirme ve eşzamanlı tüketim CI'da sınanır.

**0.9.90** (2026-11-01) — güncelleme altyapısı

- **Güncelleme betiği kendini yeniler.** Çalışan `sanalcp-update` kurulu (eski)
  kopya olduğundan yeni sürümün onarım adımları ancak bir sonraki güncellemede
  çalışıyordu. Artık release imzası ve bütünlüğü doğrulandıktan sonra yeni
  betiğe aynı argümanlarla devreder. Etkisi bu sürüm kurulduktan sonraki
  güncellemelerde görülür.
- **Paketleme.** Manifest kapsama testi manifest yeniden üretildikten sonra
  koşar; yeni asset dosyası eklenen release'lerde paketleme artık düşmez.

**0.9.89** (2026-11-01) — Rspamd belleği

- **Tek tarama süreci.** Rspamd CPU sayısına göre 2+ tarama süreci açıyordu ve
  her biri ~100 MB tutuyordu. Artık `local.d/worker-normal.inc` ile tek süreç
  çalışır; mevcut kurulumlara güncellemeyle uygulanır (dosya önceden varsa
  dokunulmaz, yapılandırma testi geçmezse geri alınır).

**0.9.88** (2026-11-01) — panel sertifikası

- **Panel SSL yenilemesi.** Panelin kendi alan adı sertifikası acme.sh ile
  yenilendiğinde nginx yeniden yüklenmiyordu; eski sertifika süresi dolana dek
  sunulabiliyordu. Kurulum artık yenileme sonrası reload komutunu kaydeder.
  Mevcut kurulumlarda Panel Ayarları'ndan SSL bir kez yeniden kurulmalıdır.
- **Bitiş tarihi.** Panel Ayarları'ndaki SSL bitiş tarihi kurulum anındaki
  değer yerine sertifika dosyasından okunur.

**0.9.87** (2026-11-01) — SSL yenileme

- **Taşınan sitelerin sertifikaları yenilenmiyordu.** acme.sh deposunda kaydı
  olmayan Let's Encrypt sertifikaları (ör. sunucu taşıma sonrası) hiç
  yenilenmiyordu. Panel 12 saatte bir kontrol eder; 20 günden az kalmış ve
  acme.sh'in yenilemediği sertifikayı kendisi yeniden alır (acme.sh kaydı da
  oluşur).
- **Bitiş tarihi gerçek sertifikadan.** Panel bitişi "şimdi + 90 gün" diye
  tahmin ediyordu; artık kurulu sertifikadan okur ve acme.sh yenilemelerinden
  sonra da eşitler. SSL uyarıları bu tarihe dayandığı için önceden susabiliyordu.

**0.9.86** (2026-11-01) — 0.9.85 düzeltmesi

- **ClamAV.** Debian'da `clamav-daemon.socket` açık kaldığı için freshclam'ın
  imza güncellemesi sonrası gönderdiği bildirim clamd'yi yeniden başlatıyordu;
  soket de kapatılır.

**0.9.85** (2026-11-01) — bellek kullanımı

- **ClamAV.** Panel taramayı `clamscan` ile yaptığı halde Debian'da `clamd`
  servisi açık kalıyor ve ~1 GB RAM'i boşa tutuyordu; kurulum ve güncelleme artık
  onu kapatır. İmza güncelleyici (`clamav-freshclam`) açılır — kapalı kaldığı
  sunucularda taramalar aylarca eski imzalarla yapılıyordu.
- **MariaDB buffer pool.** `sanalcp-optimize` havuzu artık InnoDB veri boyutunun
  2 katı olarak hesaplar (en az 256M); RAM yüzdesi yalnız tavandır. Değeri hiç
  düşürmeyen koruma kaldırıldı. Veri büyüdüğünde Optimize yeniden çalıştırılmalıdır.

**0.9.84** (2026-10-30) — güvenlik ve sağlamlık düzeltmeleri

- **Güncelleme altyapısı.** Migration dosyaları artık her biri tek işlemde
  (transaction) uygulanır ve SQL ifadeleri tırnak/yorum farkındalığıyla
  ayrıştırılır; metin içinde geçen noktalı virgüller ve satır içi yorumlar
  yanlışlıkla ayrı ifade sayılmaz.
- **Sistem aracı zaman aşımları.** Panelin çağırdığı sistem araçları (named,
  systemctl, htpasswd, quota ...) artık 30 saniye tavanıyla çalışır; takılan bir
  araç panel isteğini süresiz bloklayamaz. DNS yönetimi, kaynak limitleri ve
  parola korumalı dizinler kapsanır.
- **FTP parolası politikası.** FTP parola sıfırlamada panelin genel parola
  politikası (en az 12 karakter, harf+rakam) zorunlu hale geldi; zayıf parolalar
  sunucu tarafından reddedilir. SSH erişimi açık domain'lerde FTP parolası
  sistem parolasıyla eşleştiği için kural SSH'i de kapsar. Parola girişi artık
  gizli gösterilir ve zayıf parolada uyarı çıkar.
- Arayüz: abonelik sayfasındaki *Askıdan Al (Geri Getir)* İngilizce'de bozuk
  görünüyordu; site önizleme etiketleri ve "Ana içeriğe geç" bağlantısı çevrildi.

**0.9.83** (2026-10-30) — arayüz düzeltmesi

- Araçlar & Ayarlar ekranında *Panel erişimi*, *Panel hız sınırı* ve *Uyarı
  bildirimleri* kartları birbirine yapışık görünüyordu; aralarına boşluk eklendi.
- Başka davranış değişikliği yoktur.

**0.9.82** (2026-10-30) — uyarı bildirimleri

- **Uyarı bildirimleri.** Panel her 5 dakikada bir aktif domain'leri kontrol eder
  (site erişilebilirliği, SSL bitişi, son yedeğin doğrulaması) ve durum
  değiştiğinde Telegram ve/veya e-posta ile haber verir. Tek seferlik ağ
  aksaklığı alarm üretmez (art arda 2 başarısız kontrol gerekir); ilk kurulumda
  mevcut sorunlar için mesaj seli olmaz. Ayar: *Araçlar & Ayarlar → Uyarı
  bildirimleri*. Telegram bot token'ı şifreli saklanır ve API'den dönmez.
- **Domain sağlık kartı.** Abonelik sayfasında web, SSL, DNS, posta ve yedek
  durumu tek bakışta görünür.
- E-posta teslimat takibi yalnız posta servisi açık domain'lerde gösterilir.

**0.9.81** (2026-10-30) — güvenlik güncellemesi

- Panel **Go 1.26.10** ile derlendi. Önceki sürüm, Go standart kütüphanesindeki
  `crypto/x509` açığını (GO-2026-6809: tehlikeye girmiş ara sertifikalara
  güvenilmemesi) taşıyan 1.26.9 ile derlenmişti; panelin TLS istemcileri
  (Let's Encrypt, GitHub vb.) etkilenebilirdi. `scripts/package-release.sh`
  artık en az Go 1.26.10 ister.
- Arayüz bağımlılığı `follow-redirects` 1.16.2'ye yükseltildi (npm audit, üretim).
- Başka davranış değişikliği yoktur.

**0.9.80** (2026-10-29) — e-posta teslimat takibi

- **Teslimat geçmişi.** Postfix'in systemd journal kayıtlarından alıcı bazında
  *teslim edildi / ertelendi / geri döndü / yönlendirildi* durumları, SMTP/DSN
  yanıtı, aktarma sunucusu ve tüm yeniden denemeler izlenir. Kuyruğa alınma veya
  SMTP kabulü teslim sayılmaz; `sent` Postfix'in iletiyi sonraki sunucuya ya da
  yerel kutuya devrettiği anlamına gelir, okundu bilgisi değildir.
- Gönderen, alıcı, kuyruk kimliği, durum ve tarih aralığına göre arama; mesaj
  başına zaman çizelgesi. Yönetici tümünü, bayi yalnız müşterilerinin kayıtlarını,
  müşteri yalnız kendi alan adının kayıtlarını görür. Aynı mesajın başka
  müşteriye ait alıcıları gösterilmez. `E-posta` planı kapalı müşteriler erişemez.
- Kayıtlar yalnızca root veya `postfix` kullanıcısıyla çalışan gerçek Postfix
  programlarından kabul edilir; yerel bir kullanıcının `postfix/…` etiketli sahte
  günlük girişleri kayıt veya görünürlük oluşturamaz. Taklit edilmiş `From`
  adresi tek başına görünürlük sağlamaz; kimliği doğrulanmış SMTP kullanıcısı
  veya eşlenmiş pickup UID'si gerekir.
- Toplayıcı imleci ve kayıtlar aynı işlemde saklanır; yeniden başlatma ve
  tekrar okuma kayıt çoğaltmaz. Journal geçmişi silindiğinde ekranda kalıcı
  "geçmişte boşluk var" uyarısı çıkar. Kayıtlar 30 gün tutulur; yönetici
  `postsuper -d` ile sildiği mesajlar kapatılır, büyük/küçük harf farklı kuyruk
  kimlikleri ayrı mesajlardır.
- Posta ekranlarında Türkçe/İngilizce teslimat paneli eklendi. Genel sunucu
  kuyruk işlemleri bayiye açılmaz.
- Güncellemeden sonra panel ilk açılışta en fazla son 7 günün journal geçmişini
  içe aktarır; öncesi için kayıt bulunmaz ve bu "teslim edilmedi" anlamına gelmez.
- **Posta kutusu kotası artık uygulanıyor.** Kutu başına kota Dovecot'a iletilir
  (2.3 ve 2.4); kotayı aşan teslimat `552 5.2.2 Quota exceeded` ile reddedilir.
  Yeni kutu planın `mailbox_quota_mb` değerini devralır (0 = sınırsız; ek alan
  adları ana hesabın planını izler). Kutu kotası panelden değiştirilir ve
  Dovecot'u yeniden başlatmadan geçerli olur. Müşteri planın üstüne çıkamaz ve
  sınırsız seçemez; yönetici/bayi en çok 1 TiB'a kadar belirleyebilir. Kullanım,
  Dovecot'un `maildirsize` dosyasından ucuz okunur; henüz oluşmadıysa "bilinmiyor"
  gösterilir. Kurulu sunucularda Dovecot ayarı panel açılışında doğrulanarak
  (doveconf, hatada geri alma) otomatik uygulanır. Aktarımla gelen `quota_bytes`
  değerleri daha önce yok sayılıyordu, artık uygulanır.
- **Panel alan adı sertifikası da Let's Encrypt staging ön denemesinden geçer.**
  Önce ayrı bir geçici depoda staging ile doğrulanır, başarılıysa üretim CA'sına
  gidilir; başarısızlıkta üretim isteği yapılmaz ve mevcut sertifika korunur.
  (Site sertifikalarında bu zaten vardı.)
- Postfix `cleanup`'ın "removed (canceled)" kaydı (istemci DATA sırasında
  bağlantıyı kesti) artık teslimat kaydını kapatır; aksi halde saklama süresi
  dolmadan sonsuza dek açık kalırdı. Gerçek sunucu günlüğü (41 bin kayıt)
  ayrıştırıcıyla karşılaştırılarak bulundu.

**0.9.79** (2026-10-29) — yedekleme güvenilirliği, hesap güvenliği ve plan yetkileri

- Site yedekleri tek panel motorunda birleştirildi. Kurulum ve güncelleme eski
  günlük cron'u/betiğini kaldırır; arşivler ve domainlerin yedekleme tercihleri
  korunur. Eski `planli` kayıtları otomatik saklama havuzuna geçirilir.
- Arşivler geçici dosyada üretilip ancak başarılı tamamlanınca yayımlanır.
  Dump/tar hatasında başarı kaydı oluşmaz; DB kayıt hatasında arşiv temizlenir.
- Adet/gün saklama kuralları ve toplu temizlik domainin son doğrulanmış sağlam
  yedeğini korur; yeni yedek bekliyor veya başarısızsa sağlam eski kopya silinmez.
  Açık tek-yedek silme işlemi bu otomatik korumadan ayrıdır.
- Müşteriler Hesap Güvenliği ekranından panel parolasını ve 2FA'yı yönetebilir.
  `/cp` ve yönetici girişinden müşteri geçişi TOTP kodu istemeyi destekler.
- Müşteri ve yönetici/bayi girişleri aynı fail-closed 2FA kontrolünü kullanır.
  Kod tüketimi atomiktir; aynı kodla eşzamanlı isteklerden yalnız biri kabul edilir.
  Parola/2FA değişikliği tarayıcı oturumlarını iptal eder ve çerezi siler.
- Hizmet planlarında DNS, e-posta, veritabanı, dosya, FTP, cron, yedek ve Git
  yönetimi ayrı ayrı açılıp kapatılabilir. Müşteri menüleri/kısayolları ve
  doğrudan API erişimleri aynı plan izinlerini izler; DB kimliğiyle silme,
  parola değiştirme ve phpMyAdmin token yolları da denetlenir.
- Plan değişiklikleri mevcut oturumlarda bir sonraki istekte uygulanır. Ek
  alan adları eski plan kopyası yerine ana hesabın güncel planını izler.
  Eski planlar/plansız hesaplar tüm erişimlerini korur; bozuk politika erişim
  vermez. Yönetici/bayi destek yetkisi sahiplik sınırları içinde korunur.
- Plan modül ayarları mevcut verileri silmez, hizmetleri veya zamanlanmış
  işleri durdurmaz. İzinler yüklenemediğinde müşteri sayfaları açılmaz;
  yeniden deneme ve paket dışı modül açıklamaları Türkçe/İngilizce sunulur.

**0.9.78** (2026-10-16) — dnf disk sızıntısı düzeltmesi

- **Arka plan paket sorguları diski doldurmuyor.** PHP sürüm listesini
  hazırlayan arka plan taraması her 10 dakikada bir dnf'i 3 saniyelik
  zaman aşımıyla çalıştırıyordu. Metadata indirmesi buna sığmayınca dnf
  öldürülüyor ve `/var/cache/dnf/*/tmpdir.*` altında ~14 MB'lık bir klasör
  kalıyordu; metadata tazelenemediği için bu her turda tekrarlıyordu. 1 GB
  RAM'li bir sunucuda üç haftada 43 GB birikip diski doldurdu. Tarama artık
  tur başında önbelleği bir kez tazeliyor, sorguları yerel önbellekten
  (`dnf -C`) yapıyor ve 10 dakika yerine 6 saatte bir çalışıyor.
- Zaman aşımına uğrayan paket yöneticisi komutlarına (CVE taraması ve
  güvenlik güncellemesi kontrolü dahil) artık önce SIGTERM gönderiliyor;
  dnf/apt kendi geçici dosyalarını ve kilitlerini temizleyebiliyor.
- Diski bu yüzden dolmuş sunucularda güncellemeden önce `dnf clean all`
  ile önbelleği temizleyin.

**0.9.77** (2026-10-16) — müşteri çıkışı düzeltmesi

- **Müşteri çıkışı doğru giriş ekranına dönüyor.** `/cp` üzerinden giren
  müşteriler çıkış yaptığında (ya da oturumları düştüğünde) yönetici giriş
  ekranına gönderiliyor, orada "bu hesap yönetim paneline giriş yapamaz"
  hatası alıp takılıyordu. Çıkış artık kullanıcıyı geldiği giriş ekranına
  döndürüyor.
- Yönetici giriş ekranından doğru parolayla giriş yapmaya çalışan bir
  müşteri artık hata yerine kendi paneline alınıyor (eski yer imleri için).

**0.9.76** (2026-10-16) — müşteri girişi düzeltmesi

- **Müşteriler giriş sonrası login ekranına geri düşmüyor.** Boşta kalma
  zaman aşımı (`oturum_bosta_dakika`) açık sunucularda, panele limitten uzun
  süredir girmemiş bir müşteri doğru parolayla giriş yaptığında oturum
  çerezi yazılıyor, ancak ilk istek "oturum boşta kaldığı için sona erdi"
  ile reddedilip kullanıcı tekrar giriş ekranına gönderiliyordu. Müşteri
  girişi, yönetici girişinde olduğu gibi artık boşta kalma sayacını
  sıfırlıyor. Takılmış hesaplar güncellemeden sonra ek işlem gerekmeden
  giriş yapabilir.

**0.9.75** (2026-10-12) — parola üreteci ve dizin koruması düzeltmeleri

- **Rastgele parolalar artık her zaman politikaya uyuyor.** Panelin ürettiği
  parolalar (DB parolası "rastgele" sıfırlama, "Parola üret" butonu) rakam
  garantisi vermiyordu; yeni 12 karakter + harf/rakam kuralı nedeniyle
  sıfırlamaların ~%2-5'i "parola harf ve rakam içermeli" hatasıyla
  başarısız oluyordu. Üreteçler (Go ve tarayıcı) artık en az bir harf ve bir
  rakam garanti ediyor.
- Panel hesabı parolası reddedildiğinde gerçek neden gösteriliyor (eskiden
  rakamsız parolada da "en az 12 karakter olmalı" yazıyordu). DB parola
  sıfırlama ve yeni kullanıcı formundaki eski "6/8 karakter" ipuçları
  güncellendi.
- **htpasswd izinleri güvenli hale getirildi.** Web sunucu grubu
  çözülemezse dosyaya dokunulmuyor (eskiden 0640 root:root kalıp nginx'e
  okunamaz olabiliyordu); göç yolunda izinler dosya yerine geçmeden
  ayarlanıyor. 0.9.74 öncesi 0644 kalan dosyalar panel açılışında
  0640 root:web'e çekiliyor.
- Telemetri Firestore kuralları her alan için tip ve boyut sınırı uyguluyor
  (`firestore.rules`; Firebase'e ayrıca yayınlanmalıdır).

**0.9.74** (2026-10-10) — güvenlik sertleştirmeleri: SQL kaçışı, parola politikası, sırlar

- **SQL string kaçışı tamamlandı.** `sqlKac` yalnız backslash ve tek tırnak
  kaçırıyordu; NUL, satır sonu ve Ctrl+Z gibi karakterler eksikti. Yeni
  `MySQLStringLiteral` / `MySQLIdent` / `MySQLUserHost` yardımcıları ile
  CREATE/ALTER/DROP USER, GRANT/REVOKE ve site kopyalama sorguları güvenli
  literal üzerinden yazılıyor.
- **Parola politikası tek eşikte.** Eskiden panel 8, veritabanı 12, dizin
  koruması (htpasswd) 4, DB parola ekranı 6 karakter istiyordu. Artık her
  yerde aynı kural geçerli: **en az 12 karakter, harf ve rakam karışık, tek
  satır.** Mevcut parolalar girişte çalışmaya devam eder; yalnız yeni veya
  değiştirilen parolalar bu kurala tabidir.
- **htpasswd dosyaları 0640 root:web.** Dizin koruması hash'leri artık dünya
  tarafından okunamaz; yalnız root ve web sunucu kullanıcısı (Debian'da
  www-data, RHEL'de nginx) okuyabilir.
- **Sırlar depo ağacından çıkarıldı.** Örnek ortam dosyası (`.env.local.example`)
  eklendi; gerçek `PANEL_JWT_SECRET` / `PANEL_SECRET_KEY` değerleri
  `/etc/sanalcp/env` (0600) içinde tutulmalı, depo ağacına yazılmamalıdır.
- Frontend parola doğrulaması backend ile aynı kuralı uygular; i18n mesajları
  güncellendi.

**0.9.73** (2026-10-03) — yedekler için gün bazlı saklama süresi

- Yedekleme ekranına "Yedek saklama süresi" ayarı eklendi: gün sınırı yok,
  3 gün, 5 gün, 1 hafta veya 1 ay. Seçilen süreden eski otomatik yedekler
  diskten, uzak hedeften ve listeden silinir. Mevcut adet sınırıyla birlikte
  uygulanır; hangisi önce dolarsa o budar.
- En yeni otomatik yedek, yaşı ne olursa olsun korunur: yedekleme günlerce
  hata verse bile elde son sağlam yedek kalır. Manuel yedeklere dokunulmaz.
- Varsayılan "gün sınırı yok"tur; güncellemeyle hiçbir yedek kendiliğinden
  silinmez. Ayar kaydedildiği anda uygulanır.
- Yedek Yöneticisi üst bandında gün sınırı, domain tablosunda her domainin
  adet ve gün sınırını gösteren "Saklama" sütunu yer alır.

**0.9.72** (2026-10-02) — güvenlik sertleştirmeleri, canlı günlük ve pano performansı

- Bayi ve müşteri hesapları sunucu hatalarında iç ayrıntı (SQL hata metni,
  dosya yolları, komut çıktısı) yerine genel bir mesaj ve hata kimliği görür;
  ayrıntı sunucu günlüğüne aynı kimlikle yazılır. Yönetici ayrıntıyı görmeye
  devam eder.
- Git webhook imzası artık adresteki anahtardan ayrı bir anahtarla doğrulanır.
  Mevcut webhook'lar değişiklik gerektirmeden çalışmaya devam eder; yeni
  kurulumlarda GitHub'daki "Secret" alanına paneldeki imza anahtarı girilir.
  Webhook istekleri panel erişim günlüğüne yazılmaz.
- Eklentilere panel oturum çerezi ve API token'ı iletilmez.
- Canlı site günlüğü (Günlükler → Canlı) yeniden çalışıyor.
- Manuel webhook kurulumunda gösterilen adres `https://` olarak düzeltildi.
- Pano kaynak kullanımı ölçümü hızlandı (~155 ms → ~45 ms) ve aynı anda açık
  sekmeler tek ölçümü paylaşır.

**0.9.71** (2026-10-02) — güvenlik güncellemesi ve imzalı güncellemeler

- Panel, istemci IP adresini yalnız kendi nginx vekilinden gelen ve sunucuya
  özel bir anahtar taşıyan isteklerde başlıklardan okur. Panel IP izin listesi
  ve giriş deneme sınırı sunucudaki diğer süreçlerce atlatılamaz. Özel panel
  alan adı (443) üzerinden gelen isteklerde gerçek istemci IP'si korunur.
- `sanalcp-update`, release manifestinin imzasını sunucudaki
  `/etc/sanalcp/release-signers` anahtarıyla doğrular; imzasız veya geçersiz
  imzalı paket kurulmaz, eski sürüme dönüş `--allow-downgrade` gerektirir.
  Bu sürüme geçiş eski güncelleme aracıyla yapıldığından doğrulama bir sonraki
  güncellemeden itibaren zorunludur.
- Reverse proxy siteleri panelin kendi portlarına yönlendirilemez; yönetici
  dışındaki roller yalnız boş bir porta veya kendi uygulamalarının portuna
  yönlendirebilir.
- phpMyAdmin oturum açma iç ucu dışarıya kapatıldı; tek kullanımlık
  kimlik bilgileri kullanıldıktan hemen sonra silinir.
- Ek alan adı silinirken docroot sembolik bağ izlenmeden kaldırılır.
- Frontend bağımlılıklarındaki yüksek önemli açıklar (axios, undici,
  brace-expansion) güncellendi.

**0.9.70** (2026-09-29) — ACME ön denemesi ve Node.js/Python uygulamaları

- Let's Encrypt sertifika işlemlerinde üretim CA isteğinden önce staging
  doğrulaması eklendi. Staging hatasında mevcut sertifika korunur ve üretim
  isteği durdurulur.
- Reverse proxy siteleri için tenant kimliğinde çalışan Node.js ve Python
  servisleri eklendi. Kurulu yorumlayıcı seçimi, bağımlılık kurulumu, servis
  günlükleri ve sağlık kontrolü panelden yönetilebilir.
- Git Pull ve webhook dağıtımları ayrı worktree içinde hazırlanır. Sağlık
  kontrolü başarısızsa önceki çalışan sürüme geri dönülür; panel açılışında
  yarım kalmış geçişler uzlaştırılır.
- Canlı tenant kabul testi bu sürüm hazırlığı sırasında yapılmadı. Üretim
  uygulamasına geçmeden önce test sitesinde doğrulama önerilir.

**0.9.69** (2026-09-19) — güvenilir ve geri alınabilir yedek geri yükleme

- Yedek geri yüklemeleri HTTP isteğinden bağımsız, ilerlemesi izlenebilen ve
  kullanıcı tarafından iptal edilebilen arka plan işlerine dönüştürüldü.
- Her işlemden önce otomatik kurtarma noktası oluşturulur. Hata, iptal veya
  panel yeniden başlatması durumunda dosya ve veritabanı değişiklikleri güvenli
  kurtarma noktasından otomatik olarak geri alınır.
- Yedekler ve domainler çalışan bir geri yükleme sırasında silinemez; işler
  İşlem Merkezi'nde görünür. Uzun aktarım rotalarına ayrı zaman aşımı uygulanır.
- Arayüz geçici ağ kesintisi, sayfa yenileme veya başka sekmede başlatılan işlem
  sonrasında aktif geri yükleme işine yeniden bağlanır.
- Aynı anda iki geri yükleme çalışır ve toplam kabul edilen iş sayısı 16 ile
  sınırlıdır. Kurtarma arşivleri rastgele kimlikli benzersiz adlar kullanır.
- Gerçek MariaDB ve geçici tenant hesabıyla başarı, iptal ve yeniden başlatma
  rollback senaryolarını kapsayan canlı entegrasyon testi eklendi.

**0.9.68** (2026-09-18) — GitHub token güvenliği ve WordPress kararlılığı

- GitHub token'ı repo URL'sine, Git komut argümanlarına ve kalıcı Git ayarlarına
  yazılmaz. Şifreli bağlantı kaydı kullanılır; kimlik bilgisi yalnız seçilen
  HTTPS deposuna gönderilir ve yönlendirmeler takip edilmez.
- Eski repo URL'leri, Git ayarları ve işlem geçmişindeki kimlik bilgileri
  başlangıçta temizlenir. Git hata çıktılarında token maskelenir.
- WordPress durum sorgusunda eşzamanlı map yazımı kaldırıldı; paralel sorguların
  sonuçları tamamlandıktan sonra birleştirilir.
- Güncelleme sonrası önceden kullanılan GitHub PAT'lerini yenileyin. Temizlik,
  eski yedeklerdeki kopyaları iptal etmez. Şifreli bağlantısı bulunmayan özel
  depolar için GitHub bağlantısının yeniden kurulması gerekir.
- Gerçek HTTPS Git clone/fetch, kimlik kapsamı, yönlendirme engeli, dosya temizliği
  ve sembolik/sabit bağ koruması testleri eklendi; ilgili yarış testleri geçti.

**0.9.67** (2026-09-18) — acil SQL import ve tenant izolasyonu düzeltmeleri

- SQL import, yedek doğrulama ve geri yüklemede istemcinin yerel komut
  çalıştırması ve yerel dosya okuması kapatıldı. Yüklenen SQL artık tenant DB
  kimliğiyle işlenir; eksik kimlik durumunda root bağlantısına geri düşülmez.
- Staging/canlı site kopyalama kaynak ve hedef tenant kimlikleriyle çalışır.
  Dizinler dosya tanıtıcısıyla sabitlenerek sembolik bağ ve yol değiştirme
  saldırılarına karşı korunur.
- Uygulama paketleri özel geçici dizinde hazırlanıp tenant yetkisiyle yayınlanır.
  Kurulum, bakım ve geri yüklemedeki root recursive dosya işlemleri kaldırıldı
  veya tenant yetkisine indirildi.
- Gerçek MariaDB ve iki farklı sistem kullanıcısıyla izolasyon regresyon
  testleri eklendi. Staging kopyalama için geçici arşiv alanı gerekir; DB
  kimliği eksik eski yedeklerde metadata onarılmadan restore yapılmaz.

Ayrıntılar: [acil güvenlik düzeltmeleri](docs/SECURITY-P0-FIXES-2026-09-18.md).

**0.9.66** (2026-09-17) — güvenlik ve disk ölçümü düzeltmeleri

- Git deploy anahtarları tenant dizininde root komutları çalıştırılmadan,
  sembolik bağ takip etmeyen dosya işlemleriyle oluşturulur. Mevcut özel
  anahtar korunur; Git SSH bağlantılarında sunucu anahtarı doğrulaması zorunludur.
- İzin sıfırlama işlemindeki sembolik bağ yarışı kapatıldı; ACL güncellemesi
  tenant kimliğiyle çalışır.
- Korunan dizinlerin parola dosyaları yolun SHA-256 değeriyle ayrılır. Mevcut
  ortak dosyalar başlangıçta ayrıştırılır; özgün parolası belirlenemeyen
  çakışan kullanıcı kayıtları yeniden parola atanana kadar kilitlenir.
  Parolalar artık htpasswd komutunun argümanlarında görünmez.
- Disk ölçümleri ortak önbellek, aynı ölçüm için tek iş ve en fazla iki
  eşzamanlı tarama kullanır. Bekleyen işler ve önbellek boyutu da sınırlıdır.

Geçiş ayrıntıları: [güvenlik düzeltmeleri](docs/SECURITY-FIXES-2026-09.md).

**0.9.65** (2026-09-16)

Bayi hesabıyla müşteri seçmeden domain eklenirken verilen “domain bir
müşteriye bağlanmalı” hatası düzeltildi. Müşteri kaydı otomatik oluşturulup
domaini açan bayiye bağlanır. Otomatik müşteri oluşturulurken bayi müşteri
kotası denetlenir; başka bayinin müşterisine domain açılması reddedilir.
Bu akış için dört regresyon testi eklendi.

Frontend'in dolaylı geliştirme bağımlılığı js-yaml 4.3.2'ye güncellendi;
CPU tüketimi açığı giderildi.

**0.9.64** (2026-09-07)

Domainler, Panel Hesapları ve Müşteri Kayıtları listelerine sunucu taraflı arama
ve sayfalama eklendi. Listeler 50 kayıtlık sayfalar halinde, önceki alfabetik
sıraları korunarak yükleniyor; arama bayi ve müşteri yetki kapsamlarının içinde
çalışıyor. Eski API istemcileri query parametresi göndermediğinde dizi yanıtını
almaya devam ediyor.

Ana ekranın ilk açılışı hafifletildi: ağır WordPress, yedek ve domain istekleri
yalnız ilgili widget görünüyorsa çalışıyor; bağımsız widget'lar gereksiz yeniden
çizilmiyor. Posta özeti, satır başına alt sorgular yerine toplu SQL özetleriyle
hesaplanıyor. Veritabanı boyutları kabukta `mysql` çalıştırmak yerine mevcut root
bağlantısından okunuyor ve kısa süreli önbelleğe alınıyor.

Her API isteğinde tekrarlanan panel erişim, hız limiti ve boşta oturum ayarı
sorguları iki saniyelik ortak önbellekte birleştirildi. İlk dolum ve yenilemeler
eşzamanlı istek yığını oluşturmuyor; geçici veritabanı hatalarında son başarılı
ayar sınırlı süreyle kullanılabiliyor. Sayfalama, tenant kapsamı ve önbellek
davranışları için yeni backend testleri eklendi.

**0.9.63** (2026-09-07)

Yayın düzeltmesi: backend sürüm sabiti (`SurumNo`) ve yayınlanan binary,
`surum.json` ile eşitlendi. v0.9.62 sol menü bilgi mimarisi güncellemesinin
frontend/migration kısmı yayınlanmış ancak binary sürümü artırılmadığı için
kurulu paneller kendilerini hâlâ 0.9.61 olarak gösteriyor, panel "güncelleme
var" derken `sanalcp-update` "zaten en güncel" diyordu. Bu sürümle sunucular
0.9.63'e güncellenir ve sürüm görünümü/güncelleme kontrolü tutarlı hale gelir.

**0.9.62** (2026-09-06)

Sol menü günlük kullanım akışlarına göre yeniden düzenlendi. Sunucu genelinde
**Siteler**, **Müşteriler ve Planlar**, **Operasyon**, **Güvenlik** ve **Sistem**;
seçili domain içinde ise **Web Sitesi**, **Domain ve E-posta**, **Veri ve Yedek**,
**Geliştirici**, **Güvenlik** ve **Raporlar** bölümleri kullanılıyor. Bayi ve
müşteri menüleri de aynı bilgi mimarisi ve terminolojiyle uyumlu hale getirildi.

Menü artık akordeon gibi çalışıyor: aynı anda yalnız bir bölüm açık kalıyor ve
aktif sayfanın bölümü kendiliğinden açılıyor. Tekrarlanan veya yer tutucu
bağlantılar sol menüden kaldırıldı; sayfa rotaları korunurken işlevsel ekranlara
üst menü aramasından erişim devam ediyor.
"Kullanıcılar" ile "Müşteriler" arasındaki farkı belirginleştirmek için adlar
**Panel Hesapları** ve **Müşteri Kayıtları** olarak değiştirildi. "Araçlar ve
Ayarlar" merkezi de **Sunucu Ayarları** adıyla sadeleştirildi.

**0.9.61** (2026-09-06)

Paneldeki 85 klasik tarayıcı uyarısı, onay ve metin girişi tasarımla uyumlu
modal pencerelere dönüştürüldü. Modallar Türkçe/İngilizce, açık/koyu tema,
klavye odağı ve Escape ile iptal desteği sunuyor. Eşzamanlı uyarılar sırayla
sunuluyor; sayfa değişince bekleyen onaylar iptal ediliyor. Laravel gizli
değer girişleri parola alanında gösteriliyor; posta hizmetini kaldırmada
alan adını yazarak onaylama koşulu korunuyor.

17 sayfa ve bileşendeki kopyalama butonları ortak yapıya geçirildi. İşlem
sırasında bekleme göstergesi, gerçek başarıdan sonra iki saniyelik
**✓ Kopyalandı** bildirimi ve yeşil vurgu gösteriliyor. Aynı değeri gösteren
satırlar birbirini etkilemiyor; tekrar tıklama süreyi yeniliyor ve değer
değişiminde eski bildirim temizleniyor. Panoya erişim başarısızsa alternatif
kopyalama yöntemi, ardından elle kopyalama modalı kullanılıyor.

27 frontend testi; onay/iptal, silme işlemlerinin API sıralaması, parola
girdisi, kopyalama sonucunun beklenmesi ve geri bildirim süresini doğruluyor.

**0.9.60** (2026-09-04)

Domainler sayfasında domain adının üzerine gelindiğinde sitenin 250×250 canlı
önizlemesi gösteriliyor. Önizleme yalnız ihtiyaç anında yükleniyor; böylece
domain listesi açılırken tüm siteler için iframe oluşturulmuyor. Kart imlecin
sağında açılıyor, ekranda yer kalmadığında otomatik olarak sola geçiyor ve
tablonun kaydırma alanı tarafından kesilmiyor. Klavye odağı da destekleniyor;
SSL bulunmayan domainlerde güvenli bir bilgilendirme gösteriliyor.

**0.9.59** (2026-09-04)

Domainler ekranındaki **Sahibini değiştir** işlemi artık doğrudan aktif bayiyi
seçtiriyor ve domainin bağlı müşteri kaydındaki bayi sahipliğini güncelliyor.
Önceki sürüm yalnız müşteri bağlantısını değiştiriyor, gerçek bayi sahipliği
alanına dokunmadığı için işlem başarılı görünse bile Bayi sütununda “admin”
kalıyor ve domain hedef bayinin panelinde görünmüyordu.

Ayrıca v0.9.58 kaynaklarında gözden kaçan Go biçimlendirme hataları düzeltildi.
Release paketleme betiğine zorunlu `gofmt` kontrolü eklendi; biçimsiz bir Go
dosyası varsa paketleme artık test ve derleme aşamasına geçmeden duruyor.

**0.9.58** (2026-09-04)

**Kritik — davranış değişikliği.** Alt alan adı (subdomain) sistemi kaldırıldı.
Panel tek bir modele geçti: her site kendi Linux kullanıcısı, kendi PHP-FPM
servisi ve kendi FTP/veritabanı hesabı olan **bağımsız bir domain hesabıdır**.
`blog.alan.com` gibi bir adres isteyen artık onu doğrudan yeni bir domain olarak
ekler. Böylece her sitenin dosyaları ayrı bir ev dizininde izole olur ve her site
kendi PHP sürümünü kullanabilir — alt alan adı modelinin yapamadığı tek şey buydu.

Yeni alt alan adı oluşturulamaz; ilgili sayfa, menü girdileri ve API uçları
kaldırıldı. Panelinizde alt alan adı varsa **Sunucu → Alt Alan Adı Göçü**
ekranından taşıyın: her kayıt için yeni bir Linux kullanıcısı açılır, dosyalar
yeni hesabın `public_html` dizinine kopyalanır, sertifika taşınır, eski nginx
yapılandırması ve ana bölgedeki A kaydı temizlenir. Önce kuru çalıştırmayı
deneyin; kaynak dizin diskte bırakılır, böylece geri dönebilirsiniz.

Not: alt alan adının kendi veritabanı yoktu, ana domainin veritabanını
kullanıyordu. Göçten sonra uygulama aynı veritabanına bağlanmayı sürdürür ve
çalışır; panelde yeni domain için ayrı ve boş bir veritabanı görünür.

**Ek alan adı (addon/parked) sistemi etkilenmedi**, olduğu gibi duruyor.
Başka bir panelden aktarımda kaynaktaki alt alan adları artık atlanmaz —
hedefte bağımsız domain hesabı olarak açılır.

Ayrıca Domainler listesine "panel sahibi (müşteri)" bilgisi eklendi. "Sahip
değiştir" işlemi yalnız bu bağı güncelliyor ama listede gösterilmediği için
işlem başarılı olduğu hâlde hiçbir şey değişmemiş gibi görünüyordu.

**0.9.57** (2026-09-04)

Ana sayfadaki "Sunucu Bilgileri" kartına, çekirdek sayısının altına toplam
bellek (RAM) miktarı eklendi.

**0.9.56** (2026-09-03)

**Kritik.** Aktarımda yapılandırma dosyalarına yazılan veritabanı sunucusu adresi
`127.0.0.1` yerine artık `localhost`. Panel MySQL hesaplarını yalnız
`<kullanıcı>@localhost` olarak açıyor; `127.0.0.1` TCP bağlantısı demek olduğu ve
o host için yetki kaydı bulunmadığı için aktarılan uygulama
`Access denied (1698)` alıyordu. Hata sessizdi: hem panelin hem yöneticinin
`mysql -u … -p…` denemeleri sokete gittiği için kimlikler "çalışıyor" görünüyor,
yalnız site kırılıyordu — ve veritabanı hatasını yutan uygulamalarda bu
"parola kabul edilmiyor" gibi görünüyordu.

PHP yapılandırmalarında iki biçim daha tanınıyor: `define('DB_NAME', '…')`
(wp-config.php dışındaki elle yazılmış `config.php` dosyalarında yaygın) ve
`return ['db_name' => '…', 'db_pass' => '…']` dizi biçimi. Her iki biçim de
hedefin veritabanı adı, kullanıcısı ve parolasıyla güncelleniyor.

Yeniden yazma artık `config.local.php` dosyasını ve web kökünün üstündeki
`config.php` / `config.local.php` dosyalarını da kapsıyor; aynı dosyada const,
define ve dizi biçimlerinin hepsi sırayla deneniyor.

**0.9.55** (2026-09-03)

Canlı aktarımda web kökünün **üstünde** duran `.env` dosyasının veritabanı
bilgileri de hedefe uyarlanıyor. Dosya zaten taşınıyordu, ancak yeniden yazma
yalnız `public_html/.env` yolunu tarıyordu; bu yüzden `/home/<kullanıcı>/.env`
hedefe kaynak sunucunun veritabanı parolasıyla gidiyor ve uygulama bağlanamıyordu.

Ana dizindeki **dizinler** aktarılmaya devam etmiyor — panel modeli uygulamanın
`public_html` içinde durmasını varsayar ve ana dizini serbestçe kopyalamak
panel-yönetimli içeriği (`logs/`, `tmp/`, `ssl/`, `.ssh/`) de taşırdı. Fakat
artık **sessiz değil**: dışa aktarıcı geride kalan dizinleri listeliyor, içe
aktarma bunu sonuç ekranında uyarı olarak, canlı aktarım ise iş mesajında
"DİKKAT" satırı olarak gösteriyor. Web kökünün üstünde kod tutan siteler
(ör. `src/` + `vendor/` + `bootstrap.php`) daha önce hedefte fatal verdiği hâlde
aktarım "başarılı" görünüyordu.

**0.9.54** (2026-09-03)

0.9.53'ün release commit'i, `package-release.sh`'nin bu sürümde yeniden derlediği
`assets/sanalcp-seed-admin` binary'sini içermiyordu; `assets/SHA256SUMS` ise onun
yeni özetiyle üretilmişti. Manifest ile dosya uyuşmadığı için kurulum
(`sanalcp-install.sh`, `sha256sum -c`) o etikette durur. 0.9.54 aynı içeriği
tutarlı asset ağacıyla yayınlar; **0.9.53 kullanılmamalıdır.**

**0.9.53** (2026-09-03)

`golang.org/x/crypto` v0.55.0 → v0.56.0. Bu sürüm, `x/crypto/ssh` istemcisinde
hizmet reddine yol açabilen iki açığı kapatıyor (GO-2026-6354, GO-2026-6355);
açık semboller (`ssh.Dial`, `ssh.NewClientConn`) panelde gerçekten çağrılıyor —
uzak sunucu erişimi ve hesap aktarımı bu yolu kullanıyor.

Bağımlılık kendi `go.mod`'unda `go 1.26.0` istediği için modülün dil sürümü
1.25.0'dan 1.26.0'a çıkarıldı. Go 1.26 ile varsayılanı değişen üç GODEBUG ayarı
(`cryptocustomrand`, `tlssecpmlkem`, `urlstrictcolons`) tek tek incelendi;
hiçbiri bu kod tabanında davranış değişikliği doğurmadığı için pin gerekmedi —
gerekçeler `go.mod` içinde belgelendi.

**0.9.52** (2026-09-03)

Veritabanı detay sayfasındaki phpMyAdmin bağlantısı, sayfa başlığının sağındaki
ince bağlantı olmaktan çıkıp **Bakım** kartına taşındı; Yedekle, Geri Yükle,
Optimize Et ve Onar butonlarının yanında yeşil zeminli bir buton olarak duruyor.
Tasarım sistemine bu buton için `ta-success-button` sınıfı eklendi.

**0.9.51** (2026-09-03)

Web dosyaları çıkarılırken oluşan tar hataları okunabilir hâle geldi. Kaynak
sunucuda ileri tarihli değişiklik zamanı taşıyan dosyalar (ör. PrestaShop
`var/cache`) on binlerce zararsız "time stamp ... in the future" uyarısı
üretiyordu; hata metni baştan kırpıldığı için tar'ın çıktının sonunda bildirdiği
asıl neden mesajda hiç görünmüyordu. Uyarılar `--warning=no-timestamp` ile
susturuldu (çıkış kodunu zaten etkilemiyorlardı) ve hata özeti artık gürültü
satırlarını eleyip çıktının sonunu koruyor.

**0.9.50** (2026-09-03)

Canlı aktarımda hedef sitenin sağlık ölçümü yalnızca HTTPS üzerinden
yapılıyordu. Yeni aktarılan domainde henüz sertifika yoksa 443 isteği
eşleşmeyen-SNI güvenlik ağına (`_default443`) düşüyor; ölçülen şey sitenin
değil o catch-all vhost'un durumu oluyordu. SSL kapalıyken ölçüm artık düz HTTP
üzerinden gerçek vhost'a yapılıyor; kaynak tarafındaki ölçüm de aynı kurala
göre simetrik hâle getirildi (SSL açıkken düz HTTP'ye düşülmez, aksi hâlde 80
portunun 301'i bozuk bir siteyi sağlıklı gösterirdi).

Catch-all vhost'ları `try_files $uri /index.html;` kullanıyordu ve kurulum
`/var/www/_default80/index.html` dosyasını hiç oluşturmuyordu. Son parametre bir
URI olduğu için nginx sonsuz iç yönlendirmeye girip **her bilinmeyen host'a HTTP
500** döndürüyordu. `try_files` artık `=404` ile bitiyor ve kurulum ile
`sanalcp-update` belge kökünü bir bilgilendirme sayfasıyla birlikte oluşturuyor.

Aktarım hata özeti yeniden yazıldı. Önceki sürüm ilk boş olmayan günlük
dosyasını döndürüyordu; per-tenant PHP-FPM günlüğü her açılışta NOTICE satırı
yazdığı için nginx hata günlüğüne hiç sıra gelmiyordu. Özet artık PHP-FPM,
nginx, PHP debug ve catch-all vhost günlüklerinin tamamını tarıyor, FPM açılış
satırlarını eliyor, yalnız gerçek hata satırlarını topluyor ve 500'ü nginx'in mi
uygulamanın mı ürettiğini ayırt etmek için hedefin HTTP gövdesinden kısa bir
ipucu ekliyor.

**0.9.49** (2026-09-03)

Canlı hesap aktarımında özel PHP uygulamalarının `config.php` dosyasındaki
`DB_HOST`, `DB_NAME`, `DB_USER` ve `DB_PASS` sabitleri hedefe uyarlanırken satır
sonundaki noktalı virgül siliniyordu. Bu, dosyayı ayrıştırılamaz hâle getiriyor,
aktarılan site HTTP 500 döndüğü için sağlık karşılaştırması başarısız oluyor ve
hedef otomatik geri alınıyordu. Sabitler artık noktalı virgülleri bozmadan
güncelleniyor; regresyon testiyle korunuyor.

Per-tenant PHP-FPM ana süreci `notice` seviyesinde günlük tutuyor. Önceki
`warning` seviyesi, FPM'in worker çıktısından yakaladığı `PHP message: ...`
satırlarını da elediği için PHP fatal ve parse hataları
`/var/log/php-fpm/tenant-<kullanıcı>.log` dosyasına hiç yazılmıyordu; aktarım
hataları artık gerçek PHP hata metniyle raporlanabiliyor.

**0.9.48** (2026-09-03)

Özel PHP uygulamalarının kök `config.php` dosyasında kullandığı `DB_HOST`,
`DB_NAME`, `DB_USER` ve `DB_PASS` sabitleri canlı hesap aktarımı sırasında
hedefte oluşturulan veritabanı kimliklerine göre güncellenir. Keşif bu uygulama
biçimini tanır ve PDO/MySQL modülü gereksinimlerini hedefle karşılaştırır.

**0.9.47** (2026-09-03)

Canlı hesap aktarımında domain keşfi artık kaynak PHP sürümünü, uygulama türünü
ve uygulamanın kullandığı PHP modüllerini hedef sunucuyla karşılaştırır. Eksik
PHP sürümü veya modülü bulunan hesaplar nedenleriyle birlikte uyumsuz gösterilir
ve toplu seçime dahil edilmez.

WordPress'e ek olarak Laravel, Symfony ve PrestaShop veritabanı yapılandırmaları
hedefte oluşturulan yeni veritabanı adı ve kimlik bilgilerine göre güncellenir.
Taşınmış framework cache'leri güvenle temizlenir. Sağlık kontrolü HTTP 500 ile
sonuçlanırsa rollback öncesindeki güncel PHP-FPM/nginx hata özeti aktarım işine
kaydedilir.

**0.9.46** (2026-09-02)

Üst çubuktaki İşlemler ve Bildirimler menüsüne `Temizle` işlemi eklendi.
Tamamlanmış ve başarısız işler artık kaynak işlem geçmişi silinmeden listeden
kalıcı olarak gizlenebilir; temizlenen başarısız işler bildirim rozetinden de
düşer. Bekleyen ve çalışan işler yanlışlıkla temizlenmez, yeni işler normal
şekilde görünmeye devam eder.

**0.9.45** (2026-09-02)

SanalCP sunucuları arasında native domain aktarımı eklendi. Hedef panelden
kaynak sunucuya doğrulanmış SSH anahtarıyla bağlanılarak ana domainler
keşfedilebilir ve seçilen hesaplar toplu aktarılabilir. Web dosyaları,
veritabanları, DNS kayıtları, SSL sertifikaları, posta kutuları ve Maildir
mesajları, alias/otomatik yanıt/filtre/spam ayarları, cron görevleri, alt ve ek
alan adları ile taşınabilir güvenlik/nginx ayarları korunur.

Aktarım işleri sınırlı eşzamanlılıkla ayrı ayrı izlenir; tek domainin hatası
diğer işleri etkilemez. Kaynağa göre bozulan hedef otomatik geri alınır.
Yönlendirmeli sitelerde sağlık kontrolü artık `www` hedefini yerel sunucuda
takip eder. Kaynak zaten sağlıksızsa bu durum yanıltıcı başarı metni yerine
açıkça bildirilir.

Debian/Ubuntu hedeflerde PHP-FPM soket yolu işletim sistemi eşlemesinden
çözülür ve domain hazır olmadan önce tenant FPM gerçekten doğrulanır. Native
aktarımı kullanan WordPress sitelerinde varsayılan/çoklu veritabanı eşlemesi
korunur; `wp-config.php` hedefte üretilen güvenli DB kimlik bilgilerine göre
uyarlanır. Web kökü dışındaki uygulama yapılandırma dosyaları taşınırken SSH
anahtarları, kabuk geçmişi ve sistem profilleri özellikle dışarıda bırakılır.

Canlı kabul testlerinde küçük/toplu domainler, 560 MiB ve 9.779 dosyalı çoklu
veritabanı kullanan WordPress sitesi, SSL/DNS ve tam posta senaryosu (IMAPS,
SMTP AUTH, alias, Sieve klasörü ve ekli mesaj) kaynak/hedef karşılaştırmasıyla
doğrulandı. Frontend `browserslist` güvenlik bildirimleri de giderildi.

**0.9.44** (2026-09-01)

Profil ve Tercihler ekranındaki parola açıklaması oturum açan hesaba göre
düzeltildi. Panel yöneticisi (`admin`) artık açıkça yalnız kendi panel hesabının
parolasını değiştirdiğini görür; root/SSH uyarısı yalnız panelde root hesabıyla
oturum açılmışsa gösterilir. Başarılı parola değişikliğinde tüm mevcut oturumlar
geçersizleştirilir, tarayıcıdaki oturum çerezi silinir ve kullanıcı yeni
parolasıyla yeniden giriş yapmak üzere giriş ekranına gönderilir. Davranış
backend regresyon testiyle korunur.

**0.9.43** (2026-09-01)

`v0.9.42` release assetleri yerel makinedeki eski Go 1.25.0 toolchain'iyle
derlenmişti. Kaynak kod `govulncheck` taraması temizdi; ancak dağıtılan binary
Go 1.25.0 standard library'sini içine gömdüğü için CI binary taraması 47 eski
stdlib kaydı buldu. Binary'ler yamalı Go 1.26.7 ile yeniden üretildi. Release
paketleme betiği artık Go 1.26.7 altındaki toolchain'leri reddediyor ve üretilen
binary'nin gerçekten beklenen toolchain'i taşıdığını doğruluyor.

**0.9.42** (2026-09-01)

Debian ve Ubuntu sunucularda dashboard güvenlik denetimi etkinleştirildi. Panel,
`apt` simülasyonu üzerinden yalnız dağıtımın `security` depolarından gelen bekleyen
paketleri listeliyor; apt taşınabilir bir CVE/önem akışı sunmadığı için bunları
yanıltıcı biçimde CVE veya kritik/önemli diye etiketlemiyor. Dashboard'daki tek
tık güncelleme ve Araçlar'daki günlük otomatik güvenlik güncellemesi artık
Debian/Ubuntu'da da çalışıyor; reboot gereksinimi `/var/run/reboot-required`
üzerinden algılanıyor. Yeni kurulumlar `unattended-upgrades` paketini getiriyor,
mevcut kurulumlarda paket yoksa panel güvenli `apt-get --only-upgrade` yoluna düşüyor.

**0.9.41** (2026-09-01)

Kurulum artık sunucuyu kendisi yeniden başlatıyor. Yeni kurulumda ilk yeniden
başlatma zaten zorunluydu — disk kotası GRUB'a yazılan `rootflags=usrquota`
(XFS'te `uquota`) ile geliyor ve o bayrak çekirdeğe ancak açılışta ulaşıyor, yani
reboot edilmeden panel plan limitlerini gösterir ama sistem hiçbirini uygulamaz —
fakat bu yeniden başlatma yalnızca bir uyarı satırıyla operatöre bırakılıyordu.
Kurulumun sonunda artık "yeniden başlatmak için bir tuşa basın" istemi çıkıyor ve
tuşa basılınca sunucu yeniden başlatılıyor. İstem, panel yönetici parolasının
basıldığı kutudan sonra geldiği için parola ekranda kaybolmuyor. Terminali
olmayan (otomasyon/CI) kurulumlarda istem beklemeye takılmaz: 10 saniyelik
uyarıdan sonra yeniden başlatılır. `--no-reboot` bayrağı veya `SANALCP_REBOOT=0`
ortam değişkeni ile tamamen kapatılabilir.

Kurulum sonundaki özet ekranı düzeltildi. Panel girişi 2026-08-20'de root'tan
ayrıldığından beri özet eski metni basmaya devam ediyordu: kullanıcı adı olarak
`root`, parola olarak "sunucunun root parolası" gösteriyordu. Oysa aynı kurulum
panel root girişini kapatıyor (`root_girisi_acik=0`) ve rastgele parolalı gerçek
bir admin hesabı üretiyor; doğru bilgi ekranın epey yukarısındaki kutuda kalıyor
ve özet onunla çelişiyordu. Özet artık üretilen admin kullanıcı adını ve
parolasını gösteriyor, panel root girişinin kapalı olduğunu (SSH root erişiminin
etkilenmediğini) belirtiyor.

**0.9.40** (2026-08-31)

Domain/abonelik detayına yöneticiye özel hizmet paketi değiştirme kontrolü
eklendi. Değişiklik eski ve yeni paket adlarını gösteren onaydan sonra uygulanır;
aynı paket seçiliyken işlem kapalıdır.

Paket değişikliği sonrasında kaynak limitleri ve WAF uygulaması artık gerçek
backend aşamalarından izlenir. Panel plan kaydı, kaynak limitleri, WAF ve
tamamlanma adımlarını canlı yüzde çubuğuyla gösterir; arka plan hataları başarılı
gibi gösterilmek yerine kullanıcıya iletilir. Türkçe ve İngilizce arayüzler
desteklenir, migration gerekmez.

**0.9.39** (2026-08-30)

İngilizce panelde Güvenlik Açıkları (CVE) kartında sabit kalan dört metin
çeviriye bağlandı: "Toplam N benzersiz CVE", "· son tarama {tarih}", "Güvenlik
güncellemelerini kur" düğmesi ve temiz-sistem durumundaki "Sistem güncel" /
"Bilinen bir güvenlik açığı yok". Çeviri anahtarları zaten mevcuttu; yalnız
kullanılmıyordu. Türkçe çıktı değişmez, migration gerektirmez.

**0.9.38** (2026-08-30)

Boşta oturum zaman aşımı etkin olduğunda başarılı yeni girişin önceki oturumun
`last_activity_at` değerini miras alması giderildi. Parola doğrulaması ve çerez
yazımı başarılı olsa bile ilk API isteğinin anında 401 dönmesine yol açan sayaç
artık her başarılı girişte sıfırlanır; davranış regresyon testiyle korunur.

**0.9.37** (2026-08-30)

Üst çubuğa merkezi İşlemler ve Bildirimler görünümü eklendi. İçe aktarım,
uzak hesap taşıma, Laravel deploy ve zararlı yazılım taramaları ortak durum ve
ilerleme modeliyle tek yerden izlenebilir; aktif işler otomatik yenilenir ve
her kayıt ilgili ayrıntı ekranına bağlanır. Güvenlik korelasyonu bu özet
üzerinden de düzenli çalışmaya devam eder.

Panel güncellemesi artık başlamadan önce veritabanı, boş disk alanı, yedek
aracı, mevcut frontend ve nginx yapılandırmasını denetler. Engelleyici bir
kontrol başarısızsa hem arayüzden hem doğrudan API çağrısından güncelleme
reddedilir. Mevcut binary, frontend, migration ve DB otomatik geri dönüş
mekanizması korunmuştur.

Frontend'e gerçek React render test altyapısı eklendi. Panel erişimi, panel hız
limiti ve domain rate-limit ekranları boş veya `null` API listeleriyle sınanır.
Ayar kartları yüklenme, hata ve tekrar-dene durumlarını görünür gösterir;
profil tercihi kaydetme hataları artık sessizce yutulmaz. Domain rate-limit
olay listesindeki ek `null` çökme olasılığı da giderildi.

**0.9.36** (2026-08-29)

Araçlar ve Ayarlar ile domain Rate Limit sayfalarında görülen "Bu sayfa
yüklenemedi" hatası giderildi. Boş liste durumunda API yanıtları `[]` yerine
`null` üretiyordu; panel bu alanlarda doğrudan `.join()` çağırdığı için sayfa
render sırasında çöküyordu. Hata, hiç panel erişim kısıtı veya IP istisnası
tanımlanmamış kurulumlarda — yani varsayılan durumda — her zaman oluşuyordu.

Panel erişim CIDR'leri, panel hız limiti IP istisnaları, domain rate limit IP ve
yol istisnaları ile rate limit olay listesi artık boşken de dizi olarak
kodlanıyor. Kaydetme yanıtı da isteğin ham hâlini değil gerçekten saklanan
normalize listeyi döndürüyor. Panel tarafında bu alanlar ayrıca null'a karşı
korumaya alındı.

**0.9.35** (2026-08-29)

Panel sürüm güncellemesi sırasında beyaz sayfa sorunu giderildi. Yeni sürüm
yayınlandığında `frontend-dist` yeni içerik hash'leriyle değiştiği için, o
sırada açık kalan sekmeler artık var olmayan JavaScript parçalarını istiyor ve
404 alıyordu; panelde hata sınırı bulunmadığından React ağacı tümüyle çöküp
kullanıcıya boş beyaz sayfa gösteriliyordu.

Sayfa parçaları, çeviri dosyaları ve Vite ön-yükleme hataları artık tanınıyor ve
sayfa bir kez otomatik yenileniyor; `index.html` no-store ile sunulduğu için
yenileme taze dosyalarla açılır. Yenileme sorunu çözmezse sonsuz döngü yerine
yenileme ve anasayfa seçenekleri sunan bir hata kartı gösterilir. Panele ayrıca
genel bir hata sınırı eklendi: bir sayfa render sırasında hata verdiğinde menü ve
üst çubuk ayakta kalır, başka bir sayfaya geçiş normal çalışır.

**0.9.34** (2026-08-29)

Gelişmiş zararlı yazılım ve bütünlük motoru eklendi. PHP webshell içerik
sinyalleri ve yazılabilir konum sezgileri açıklanabilir 0–100 risk puanında
birleştirilir; zayıf tek sinyaller bulgu üretmez. WordPress çekirdek dosyaları
resmî checksum'larla tenant kimliğinde doğrulanır. Yanlış-pozitif istisnaları
yalnız tam dosya yolu, imza ve SHA-256 özeti değişmediği sürece geçerlidir.
Karantina ve geri alma işlemleri symlink takip etmez, değişmiş kaynağı veya dolu
hedefi reddeder ve veritabanı hatasında dosya hareketini geri alır.

Güvenlik bildirim merkezi; giriş, ModSecurity/WAF, zararlı dosya ve başarısız
deploy/taşıma olaylarını zaman pencerelerinde ilişkilendirir. Tekrarlanan olaylar
birleştirilir, önem seviyesi atanır ve açık/çözüldü durumu panelden yönetilir.

HTTP/3 desteği nginx yetenek algılamasıyla güvenli biçimde açılabilir. Genel PHP,
WordPress ve PrestaShop cache profilleri ile oturum/sepet/ödeme bypass kuralları
eklendi; yerel HTTPS üzerinden ardışık TTFB ve cache HIT/MISS ölçümü yapılabilir.

**0.9.33** (2026-08-29)

Panel güvenliği ve operasyon araçları genişletildi. Panel API'si IPv4/IPv6
CIDR allowlist'i, geçici erişim ve root kurtarma komutuyla sınırlandırılabilir.
Panel ve domain trafiğine bot/rate-limit profilleri, istisnalar, gözlem kayıtları
ve nginx doğrulamalı geri alma eklendi. cPanel, Plesk ve DirectAdmin'den SSH
üzerinden site taşıma arka plan işleriyle desteklendi. Laravel keşif, maskeli
`.env`, izin listeli Artisan, deploy sağlık kapısı ve otomatik geri alma
özellikleri eklendi.

**0.9.32** (2026-08-28)

Domain yedekleri için doğrulanmış felaket kurtarma katmanı eklendi. Yeni
yedekler güvenli arşiv çıkarma, manifest/domain eşleşmesi, dosya ağacı ve
SHA-256 bütünlüğüyle doğrulanır; SQL dump'ları yalnız rastgele geçici şemaya
yetkili tek kullanımlık MariaDB hesabıyla gerçekten geri yüklenir. En yeni
yedekler periyodik olarak yeniden sınanır. Panel doğrulama durumunu, zamanı ve
hata ayrıntısını gösterir. Her geri yükleme öncesinde aynı kanıt tekrar üretilir;
özet değişmiş veya yedek bozuksa işlem fail-closed engellenir. Yıkıcı iç
işlemlerin kurtarma noktaları doğrulanmadan işlem başlamaz.

**0.9.31** (2026-08-28)

PrestaShop operasyon araç seti eklendi. Panel kurulu mağazayı güvenli biçimde
keşfeder; sürüm, PHP, modül, cache, SSL, veritabanı ve kurulum dizini sağlığını
özetler. Bakım modu açılıp kapatılabilir, bilinen PrestaShop cache dizinleri
temizlenebilir ve en güncel uygulama günlüğü görüntülenebilir. Bakım modu
değişikliklerinden önce tam kurtarma noktası zorunludur; ayrıca elle kurtarma
noktası oluşturulabilir. Yapılandırma ve log erişimleri tenant jail ve symlink
kontrollerinden geçer, mağaza DB işlemleri kendi düşük yetkili hesabıyla yapılır.

**0.9.30** (2026-08-28)

Mevcut Web Sitesi İçe Aktarım aracı güvenli taşıma iş akışına yükseltildi.
Dosya çıkarma ve SQL içe aktarma işlemleri kalıcı arka plan işi olarak çalışır;
yüzde, işlem adımı, hata ve kurtarma dosyası panelde izlenebilir. Her uygulama
öncesinde tam kurtarma noktası zorunludur. Kısmi dosya veya SQL hatasında ilgili
bölüm otomatik geri yüklenir; aynı domain için çakışan aktarım engellenir.
Aktarım sonrası dosya, veritabanı kaydı ve yerel HTTP sağlık kontrolü eklendi.

**0.9.29** (2026-08-28)

Gerçek staging ortamı eklendi. Her staging sitesi ayrı Linux kullanıcısı,
PHP-FPM/vhost ve MariaDB kullanıcı/veritabanıyla sağlanır; WordPress, Laravel ve
PrestaShop bağlantı ayarları staging kimliklerine çevrilir ve arama motorları
`X-Robots-Tag` ile engellenir. Dosyalar ve veritabanı ayrı ayrı canlıya
gönderilebilir. Her gönderimden önce canlı sitenin tam kurtarma yedeğinin
başarıyla oluşturulması zorunludur; yedek alınamazsa işlem başlamaz.

**0.9.28** (2026-08-28)

Cloudflare entegrasyonu eklendi. Yönetici Cloudflare API token'ını bağlantı
doğrulamasından sonra AES-256-GCM ile şifreli saklayabilir. Domainler hesapta
adı birebir eşleşen aktif zone'a bağlanabilir; Cloudflare DNS kayıtları
listelenebilir, oluşturulabilir, güncellenebilir ve silinebilir. A/AAAA/CNAME
kayıtlarında turuncu bulut proxy durumu yönetilebilir ve zone cache'i tek
tıkla tamamen temizlenebilir.

Token tarayıcıya geri gönderilmez. Domain işlemleri mevcut müşteri/bayi kapsam
kontrolünden geçer ve kayıt uçları yalnız domain için sunucu tarafında saklanan
zone kimliğini kullanır. Cloudflare API istemcisi için Bearer doğrulama, zone
eşleme, hata mesajında token sızdırmama ve zone-sınırlı kayıt testleri eklendi.

**0.9.27** (2026-08-28)

Aylık kurtarma tatbikatı servisinin systemd sandbox'ı, `nginx -t` komutunun
`/var/log/nginx` hedeflerini açabilmesine izin verecek şekilde düzeltildi. İlk
0.9.26 kurulumunda restore tatbikatı 47 tabloyu başarıyla açsa da bu sandbox
kısıtı nginx kontrolünü yanlış-negatif gösteriyordu.

**0.9.26** (2026-08-28)

Kurtarma ve regresyon güvenlik ağı eklendi. Son panel veritabanı yedeğini
salt-okunur sağlık kontrolleriyle doğrulayan ve isteğe bağlı olarak rastgele
geçici bir veritabanına gerçekten geri açan `sanalcp-recovery-check` aracı
eklendi. Aylık systemd timer'ı restore tatbikatını otomatik çalıştırıp sonucu
journald'a kaydeder.

Core onarımının sağlık kontrolü başarısız olduğunda rollback artık yalnız
binary ve veritabanını değil frontend ile migration dizinini de onarım öncesi
duruma döndürüyor. Canonical restore assetleri SHA-256 manifestiyle doğrulanıyor;
DB yedekleri de geçerli gzip olmanın yanında `panel` şeması ve tablo tanımı
içermek zorunda. Sağlıksız release senaryosunu gerçek servislerden izole şekilde
sınayan kabul testleri CI'a eklendi.

**0.9.25** (2026-08-28)

Güncelleme betiğinin disk kotası onarımı ext2/3/4 sistemlerini de kapsayacak
şekilde düzeltildi. `/etc/default/grub` doğru olsa bile yeni bir BLS kernel
kaydında eksik kalabilen `rootflags=usrquota` artık tüm kernel kayıtlarına
yeniden uygulanır. Eski ext kurulumlar için kalıcı `quotacheck + quotaon`
systemd birimi de updater tarafından oluşturulup etkinleştirilir.

**0.9.24** (2026-08-28)

Sunucu Bakımı bölümündeki 15 kart, üçlü satırlar halinde beş ayrı renk
ailesiyle gruplandırıldı. Açık ve koyu tema için yeşil, mavi, amber, mor ve
gül tonları eklendi.

**0.9.23** (2026-08-28)

Swap bulunmayan sunucularda boş kaynak listesinin `null` dönmesi nedeniyle
Sunucu Ayarları sayfasını düşüren frontend hatası giderildi. Sistem bilgi
yanıtlarındaki liste alanları artık boşken de tutarlı biçimde `[]` döner.

**0.9.22** (2026-08-28)

Sunucu bakımı bölümüne yedi yeni yönetim ve sağlık kartı eklendi:

- Günlük systemd zamanlayıcısıyla otomatik güvenlik güncellemeleri ve isteğe bağlı
  yeniden başlatma,
- hostname, sunucu IP'leri, A/AAAA ve PTR uyumluluk denetimi,
- disk ve inode uyarı eşikleri ile büyük sistem dizinlerinin görünümü,
- çalışan/kurulu kernel karşılaştırması, son açılış ve reboot gereksinimi,
- journald disk kullanımı, kalıcı boyut sınırı ve güvenli vacuum işlemi,
- NetworkManager üzerinden kesintisiz DNS çözümleyici ayarı ve çözümleme testi,
- swap durumu, kalıcı swap dosyası oluşturma ve swappiness yönetimi.

Tüm değiştiren uçlar yalnız yöneticilere açıktır. DNS ayarı IP doğrulaması ve
çözümleme sonrası geri alma koruması kullanır; swap oluşturma boş disk alanını
önceden denetler ve kullanıcı onayı gerektirir.

**0.9.21** (2026-08-28)

Sunucu Saati kartındaki `Yerel` etiketi daha anlaşılır olması için
`Sunucu saati` olarak değiştirildi ve UTC satırı arayüzden kaldırıldı.

**0.9.20** (2026-08-28)

`Araçlar ve Ayarlar → Sunucu bakımı` bölümüne **Sunucu Saati** kartı eklendi.
Kart yerel ve UTC saati, etkin saat dilimini ve NTP senkronizasyon durumunu
gösterir. Yönetici, sistemin desteklediği saat dilimleri arasından seçim yapabilir
ve otomatik NTP eşitlemesini açıp kapatabilir. Saat dilimi yalnız
`timedatectl list-timezones` çıktısına göre doğrulanır; NTP uygulaması başarısız
olursa önceki saat dilimi geri yüklenir. Manuel saat girişi güvenlik ve zaman
tutarlılığı nedeniyle sunulmaz.

**0.9.19** (2026-08-27)

Yeni domain oluşturma akışına **Reverse Proxy** site tipi eklendi:

- Sunucuda `127.0.0.1` üzerinde çalışan Node.js, Next.js ve benzeri uygulamalar
  alan adına HTTP veya HTTPS upstream ile bağlanabilir.
- WebSocket yükseltmesi, gerçek istemci IP'si ve `X-Forwarded-*` başlıkları
  desteklenir.
- Hedef protokolü, portu ve WebSocket ayarı domainin Web Sunucusu sayfasından
  sonradan değiştirilebilir; `nginx -t` başarısız olursa eski hedef korunur.
- Proxy hedefi iç ağ erişimi ve SSRF riskine karşı yalnız loopback ile sınırlıdır;
  panelin kullandığı `8080`, `8443` ve `10080` portları engellenir.
- Reverse Proxy hesaplarında gereksiz MySQL veritabanı oluşturulmaz. Migration
  `0070_reverse_proxy.sql` mevcut domainleri değiştirmeden yeni proxy alanlarını ekler.

**0.9.18** (2026-08-27)

Uygulama kartlarında jenerik yer tutucu yerine her uygulamanın kendi ikonu
gösteriliyor. Domain alt sayfalarında breadcrumb'ın domain bağlantısını
kaybetmesi giderildi.

**0.9.17** (2026-08-27)

Farklı uygulamaların tanıma (marker) dosyalarının çakışması giderildi: aynı
dizinde birden fazla uygulama tanınabildiğinde liste yanlış uygulamayı
gösterebiliyordu. Çakışma regresyon testiyle korunuyor.

**0.9.16** (2026-08-27)

Uygulama kataloğuna **MediaWiki, Nextcloud ve phpBB** eklendi. Her sürücü kendi
minimum/maksimum PHP sürümünü, veritabanı ön ekini ve tanıma dosyasını
tanımlar; çerçevenin ortak kur/güncelle/sil akışı değişmedi.

**0.9.15** (2026-08-27)

Uygulama kataloğu **Joomla, Drupal, OpenCart, Matomo ve Grav** ile genişletildi.
0.9.14'te CDN kaynağı HTTP 522 döndüğü için gizlenen **PrestaShop** sürücüsü de
bu sürümde yeniden açıldı. Grav veritabanı gerektirmediği için kurulumunda
MySQL veritabanı oluşturulmaz.

**0.9.14** (2026-08-26)

Uygulama kurulum çerçevesi eklendi. Tek bir **Uygulamalar** menüsü altından
1-tık kur / güncelle / sil akışı çalışır; her uygulama `apps.Uygulama` arayüzünü
uygulayıp registry'ye kendini kaydeder, ortak HTTP uçları bu registry üzerinden
çalışır. İlk sürücüler WordPress (mevcut wp-cli akışına dokunmadan adapter ile)
ve PrestaShop'tur.

Tüm veritabanı işlemleri root yetki yoluna (`hesaplar.MySQLDropDB` /
`MySQLDropDBKeepUser`) taşındı; kurulum ve silme geri alma yollarındaki orphan
veritabanı riski giderildi. Arşiv açma zip-slip'e karşı korumalıdır.

PrestaShop, ilk canlı smoke testte `download.prestashop.com` HTTP 522 döndüğü
için bu sürümde panelde gizlendi (0.9.15'te geri açıldı).

**0.9.13** (2026-08-26)

WordPress güncellemesinin `TMPDIR` izin hatasıyla başarısız olması giderildi;
wp-cli artık tenant'ın erişebildiği bir geçici dizinle çalıştırılıyor.

**0.9.12** (2026-08-25)

0.9.11'deki Veritabanı Yönet sayfasında kod incelemesinden kalan küçük
tutarlılık ve sağlamlaştırma düzeltmeleri: isim değiştirmede güvenli sıra
(metadata güncellemesi geri dönüşü olmayan silmeden önce), yedek geri
yüklemede eşzamanlılık sınırı ve büyük dosya kesme davranışı, birkaç
sessizce yutulan hata artık düzgün yanıt dönüyor. Kullanıcı akışlarında
davranış değişikliği yok, migration gerektirmez.

**0.9.11** (2026-08-25)

Domain > Veritabanları ekranına, her veritabanı için ayrı bir "Yönet" sayfası
eklendi:

- **Genel bilgi**: boyut, karakter seti/sıralama, isim değiştirme (uygulama
  yapılandırma dosyalarınızı elle güncellemeniz gerekebileceğine dair uyarıyla).
- **Kullanıcılar**: aynı veritabanına birden fazla kullanıcı bağlanabilir —
  ekleme, şifre değiştirme, kaldırma (tek kullanıcıysa korumalı).
- **Bakım**: tek tıkla gzip yedekleme, .sql/.sql.gz'den geri yükleme, optimize
  ve onar.

phpMyAdmin erişimi bu yeni sayfaya taşındı. Kullanıcı akışlarında geriye dönük
kırılma yok, migration gerektirmez.

**0.9.10** (2026-08-25)

Domain detayında "Paket ve Kaynaklar" kartına inode kullanım/limit göstergesi
eklendi. Kullanıcı akışlarında davranış değişikliği yok, migration gerektirmez.

**0.9.9** (2026-08-25)

Arka plan ağ isteklerinde küçük bir düzeltme. Kullanıcı akışlarında davranış
değişikliği yok, migration gerektirmez.

**0.9.8** (2026-08-24)

Araçlar ve Ayarlar sayfasına, kurulumu tanımlayan bir lisans numarası kartı eklendi.

- **Araçlar ve Ayarlar**: "Sunucu bakımı" bölümüne yeni bir kart eklendi — kurulumun
  benzersiz kimliğini gösterir, kopyala düğmesi vardır. Destek talebinde paylaşmak
  için kullanılabilir.
- Kullanıcı akışlarında davranış değişikliği yok, migration gerektirmez. Mevcut
  kurulumlarda tek `sanalcp-update` yeterli.

## 0.9.x — Panel girişi root'tan ayrıldı, güvenlik sertleştirme

**0.9.7** (2026-08-23)

Hesap parolası, veritabanı parola sıfırlama, e-posta kutusu ve dizin şifre
koruma ekranlarına ortak güvenli parola üreteci ve göster/gizle düğmesi eklendi.
Kullanıcı akışlarında davranış değişikliği yok, migration gerektirmez.

**0.9.6** (2026-08-23)

Frontend'e ESLint (flat config) kuruldu ve CI'a lint job'ı eklendi. Süreçte 33
gerçek `jsx-a11y` hatası düzeltildi (klavye desteği, label-input eşleştirmesi).
Kullanıcı akışlarında davranış değişikliği yok.

**0.9.5** (2026-08-23)

`ACME_STAGING=1` ortam değişkeniyle Let's Encrypt `--issue` çağrılarına staging
sunucusu eklenebiliyor; manuel ve CI testlerinde üretim rate-limit'ine
takılmadan doğrulama yapılabilir. Varsayılan davranış (prod API) değişmedi.

**0.9.4** (2026-08-23)

`/admin/backups/temizle` artık domain başına ayrı `SELECT`/`DELETE` yerine tek
`SELECT ... IN (...)` ve tek `DELETE ... IN (...)` kullanıyor; çok domainli
kurulumlarda yedek temizliğindeki N+1 sorgu giderildi.

**0.9.3** (2026-08-21)

`/api/v1/eklenti-bundle/{ad}/app.js` ucu `RequireAuth` + `BayiVeUstu` zincirine
alındı. Uç HttpOnly çerez taşıdığı için kimlik doğrulamasız erişime açık
kalmamalıydı; güvenlik denetimindeki 4.4 maddesi kapandı.

**0.9.2** (2026-08-21)

Güvenlik güncellemesi:

- Panel oturumu **HttpOnly çerezine** taşındı — tarayıcıda çalışan bir XSS ile
  oturum çalınamaz.
- Antivirüs taramasına eşzamanlılık sınırı eklendi
  (`PANEL_AV_MAX_CONCURRENT`, varsayılan 1).
- Ortak `WriteExecError` yardımcısı ve onu kullanan 9 uç ile uzun komut
  çıktılarının hata yanıtıyla sızması ve DoS yüzeyi kapatıldı.

Mevcut kurulumlarda tek `sanalcp-update` yeterli, migration yok.

**0.9.1** (2026-08-20)

Arayüz düzeni ve yeni bir sunucu kapatma düğmesi.

- **Araçlar ve Ayarlar**: sunucu bakımı kartları tek sütunda tam genişlik
  duruyordu, artık geniş ekranda satırda üç, tablette iki kart. "Sunucu root
  parolasıyla panel girişi" kartı tam satır kaldı.
- **Sunucuyu Kapat** düğmesi eklendi (sayfa başlığında, turuncuya alınan
  yeniden başlat düğmesinin yanında, kırmızı). Yazılımsal kapatmadır:
  `systemctl poweroff` ile systemd servisleri düzenli durdurur, dosya
  sistemlerini senkronize edip söker, sonra gücü keser. **Yeniden başlatmanın
  aksine bu işlem kendiliğinden geri gelmez** — sunucuyu ancak sağlayıcı
  panelinden veya fiziksel olarak açabilirsiniz. Bu yüzden onay adımı daha
  ağırdır: kutuya `KAPAT` yazmak gerekir. Uç yalnız admin rolüne açıktır.
- **Profil**: kartlar geniş ekranda ikişerli; Tercihler tam satır.
- **Listeler ilk sütuna göre alfabetik sıralanıyor** — domainler, DNS, e-posta,
  veritabanları, SSL, kullanıcılar, müşteriler. Sıralama Türkçe harf sırasına
  göre yapılır (ç, ğ, ı, ö, ş, ü) ve sayı içeren adlarda doğal sıra korunur
  (`db2` < `db10`). Not: SSL listesi önceden en yakın sertifika bitişine göre
  sıralıydı; süresi dolan/dolmak üzere olanlar artık listenin başında değil ama
  üstteki özet rozetlerinde ve satır rozetlerinde görünmeye devam ediyor.
- Panel favicon'una `.ico` yedeği eklendi.

**0.9.0** (2026-08-20)

Panel girişi artık sunucunun root parolasına bağlı değil.

İlk sürümden bu yana panele `root` kullanıcı adı ve **sunucunun root parolasıyla**
giriliyordu; panel bu parolayı doğrudan `/etc/shadow`'dan okuyup doğruluyordu.
Bunun iki sonucu vardı:

- Sunucuda `passwd` çalıştırmak panel girişini **haber vermeden** bozuyordu.
  Panel başarısız girişleri `audit_log` tablosuna yazdığı için journald sessiz
  kalıyor, sebep de görünmüyordu.
- Panelin web arayüzü, sunucunun en yetkili kimlik bilgisini kabul eden bir
  saldırı yüzeyi haline geliyordu.

Bu sürümde panelin kendi yönetici hesabı var:

- **Yeni kurulumlar** kurulum sırasında bir admin hesabı üretir
  (`--admin-kullanici` ile ad verilebilir, varsayılan `admin`). Parola yalnız
  ekrana basılır, diske yazılmaz. Kurulum root girişini kapalı başlatır.
- **Mevcut kurulumlarda hiçbir şey bozulmaz.** Migration `root_girisi_acik`
  sütununu `1` varsayılanıyla ekler; bugüne kadar nasıl giriyorsanız öyle
  girmeye devam edersiniz.
- Geçiş üç adım: Kullanıcılar ekranından admin rolünde bir hesap açın, o
  hesapla girip çalıştığını doğrulayın, sonra **Araçlar ve Ayarlar → Sunucu
  Bakımı → "Sunucu root parolasıyla panel girişi"** kartından root girişini
  kapatın.

İki bağımsız kilitlenme koruması var. Root dışında aktif bir yönetici hesabı
yoksa panel root girişini kapatmayı reddeder; ayrıca root girişi kapalıyken
sistemdeki son gerçek yönetici hesabı silinemez ya da askıya alınamaz (root
satırı bu sayıma dahil edilmez, çünkü o hesapla girilemez — sayılsaydı tek
adımda panele kimsenin giremeyeceği bir duruma düşülebilirdi).

Kapatmak yalnız yeni girişleri durdurmakla kalmaz: **root'un canlı oturumları
düşürülür** (`auth_version` artırılır) ve **API token'ları iptal edilir**. Üç
yazma tek transaction'da yapılır — yarım uygulanmış bir kapatma (bayrak kapalı,
token'lar canlı) mümkün değil.

**SSH root erişimi bu değişiklikten hiç etkilenmez**; sunucunun root parolası
iptal edilmez. Panelden kilitlenirseniz SSH ile geri açabilirsiniz:

```
mysql panel -e "UPDATE panel_ayarlari SET root_girisi_acik=1 WHERE id=1;"
```

---

## 0.8.x — Debian desteği

**0.8.0** (2026-08-19)

Panel artık **Debian 12 (bookworm)** ve **Debian 13 (trixie)** üzerinde kuruluyor.
AlmaLinux/RHEL desteği aynen sürüyor; tek bir kurulum betiği iki aileyi de kuruyor.

- PHP paketleri Debian'da **deb.sury.org** deposundan gelir (7.4 – 8.5).
  Depo anahtarı `signed-by` ile yalnız o depoya kapsanır, `apt-key` kullanılmaz.
- İşletim sistemi farkları tek bir tabloda toplandı: Go tarafında
  `internal/osfam`, shell tarafında `assets/ops/sanalcp-ortak.sh`. İkisinin
  tutarlı kalmasını bir eşlik testi zorluyor.
- **Dovecot 2.4** için ayrı yapılandırma şablonu var (2.4 yapılandırma dilini
  kırdı: `mail_location` kalktı, `passdb`/`userdb` adlandırılmış blok istiyor,
  SQL bağlantısı ayrı dosyadan değil conf'un içinden geliyor). Şablon dovecot
  sürümüne göre otomatik seçilir.
- BIND, Pure-FTPd, OpenDKIM ve PHP-FPM için Debian'a özgü yol/servis/paket
  adları ve AppArmor kısıtları karşılandı.

### 🔴 Disk kotası düzeltmesi — Debian 12 ve 13'ü etkiliyordu

Kota, **ikinci yeniden başlatmadan itibaren sessizce devre dışı kalıyordu.**
Muhasebe çalışmaya devam ediyor, `repquota` doğru sayılar gösteriyor, panel
kullanımı doğru raporluyor — ama **hiçbir limit uygulanmıyordu**. Tek bir
yeniden başlatma sonrası her şey sağlıklı görünüyordu; hata ancak ikinci
yeniden başlatmada ortaya çıkıyor.

Nedeni, kota biriminin `quotacheck` (bir kez gerekli) ile `quotaon` (her
açılışta gerekli) işlerini tek bir "yalnızca ilk açılışta çalış" koşulunun
altında birleştirmesiydi.

Bu güncelleme kotayı **yeniden başlatma gerekmeden** onarır. Güncelleme
sonrasında teyit etmek için:

```
quotaon -p -u /        # "user quota on / (...) is on" demeli
```

### Diğer düzeltmeler

- Postfix `main.cf`'te tekrar eden anahtarlar temizleniyor. Bunlar postfix'i
  bozmuyordu (sonuncusu kazanır) ama her `postfix`, `postconf`, `sendmail` ve
  `mailq` çağrısında `overriding earlier entry` uyarısı bastırıp gerçek
  uyarıları gömüyordu.
- Kullanılmayan PHP-FPM master süreçleri durduruluyor. Debian'da paket
  kurulumu her PHP sürümünün servisini başlattığı için taze bir sunucuda yedi
  master birden çalışıyordu (ölçüldü: ~197 MB). Bir sürümün master'ı artık
  yalnız o sürümde site varsa çalışır; gerektiğinde otomatik açılır.
- Sanal posta kutularına teslimat Dovecot 2.4'te hiç çalışmıyordu (iki ayrı
  neden: INBOX'ın mbox yolunda aranması ve LMTP'nin adresten alan adını
  kırpması). Her ikisi de düzeltildi.

### Bu sürümde Debian/Ubuntu'da kapalı olan iki özellik

Yarım çalışan bir ekran yerine, çalışmayan özellik kapatıldı ve **nedeni panelde
yazıyor**:

- **Apache backend** (nginx önde, Apache arkada). Yapılandırma düzeni Debian'da
  RHEL'dekinden tamamen farklı. Seçenek artık menüde devre dışı görünüyor ve
  gerekçesi yazıyor. Bu sürümden önce seçilebiliyordu ve seçilince **site 502
  veriyordu**; güncelleme, bu duruma düşmüş siteleri açılışta otomatik onarır.
- **Güvenlik açığı (CVE) taraması.** RHEL'in `dnf updateinfo --security`
  çıktısının Debian'da doğrudan karşılığı yok. Panel "0 açık" gibi yanıltıcı bir
  sayı göstermek yerine taramanın desteklenmediğini söylüyor.

### Ubuntu

**Ubuntu 26.04 LTS ve Ubuntu 24.04 LTS** canlı test edildi ve desteklenmektedir.

Ubuntu 24.04'e özgü bir düzeltme — **disk kotası çalışmıyordu.** Ubuntu, ext4
kotasının ihtiyaç duyduğu çekirdek modülünü ayrı bir pakette
(`linux-modules-extra-*`) gönderiyor ve bulut sunucu imajları bu paketi
kurmuyor. Modül olmadan kota hiç açılmıyor, üstelik her şey sağlıklı görünüyor:
disk kotalı bağlanmış, muhasebe dosyası üretilmiş, servis çalışıyor — ama tek
bir limit uygulanmıyor. Kurulum artık modülü tespit edip gerekiyorsa kuruyor,
her açılışta yüklenmesini sağlıyor ve sağlayamazsa bunu açıkça bildiriyor.

Ubuntu'ya özgü bir düzeltme: Ubuntu'nun rspamd paketi `redis-server`'ı
Recommends olarak getirir (Debian'da bu satır `valkey-server | redis-server`
alternatifli olduğu için sorun çıkmaz). Sonuçta hem valkey hem redis kurulu ve
etkin kalıyor, açılışta 6379 portunu hangisinin kapacağı yarışa dönüşüyordu —
kaybeden servis başlamıyor, panelin önbellek ayarları (bellek limiti, tahliye
politikası, parola) uygulanmamış hâlde kalıyordu. Kurulum artık kullanılmayan
önbellek servisini devre dışı bırakıyor.

---

## 0.7.x — Otomatik saldırı engelleme ve yönetim API'si

**0.7.1** (2026-08-18) — **acil yama, 0.7.0 kullanılmamalıdır**

0.7.0 ile gelen `0068_api_tokenlari.sql`, `api_tokenlari.user_id` kolonunu `BIGINT`
(signed) tanımlıyordu; oysa referans verdiği `users.id` panelin ilk sürümünden beri
`BIGINT UNSIGNED`. InnoDB, foreign key'de imza uyuşmazlığını reddeder:

```
ERROR 1005 (HY000): Can't create table `panel`.`api_tokenlari`
(errno: 150 "Foreign key constraint is incorrectly formed")
```

Migration başarısız olunca panel açılışta duruyor ve **hiç ayağa kalkmıyordu**. Bu,
0.7.0'a güncelleyen ve sıfırdan kuran tüm sunucuları etkiliyordu. 0.7.1 yalnızca bu
kolonu `BIGINT UNSIGNED` yapar; başka davranış değişikliği yoktur.

- **Geri dönüş (rollback) güçlendirildi.** `sanalcp-update` başarısız bir güncellemede
  binary'yi ve veritabanını güncelleme öncesine döndürüyor, ancak migration
  **dosyalarını** diskte yeni sürümden bırakıyordu. Migration çalıştırıcısı uygulanmış
  her dosyanın sha256'sını tuttuğu için, veritabanı geri alınıp diskteki dosya yeni
  kalınca eski binary de açılamıyor ve kurtarılabilir bir geri dönüş tam kesintiye
  dönüşüyordu. Artık migration dizininin tam kopyası güncelleme öncesinde alınıyor ve
  geri dönüşte yerine konuyor. Bu iyileştirme, sunucudaki güncelleme aracı yenilendiği
  için **bir sonraki** güncellemeden itibaren geçerlidir.
- **Migration smoke testi eklendi.** Depodaki tüm migration'lar boş bir veritabanına
  baştan sona uygulanıp idempotentlikleri doğrulanıyor. Bu hata hiçbir teste
  takılmamıştı çünkü migration'lar test sırasında hiç çalıştırılmıyordu.

**0.7.0** (2026-08-18)

**Otomatik saldırı engelleme (fail2ban muadili) — YENİ.** Panel, sistem servislerinin
kimlik doğrulama hatalarını journald üzerinden izler; bir IP belirlenen pencerede eşiği
aşarsa nftables tarafında süreli engellenir. Ayrı bir servis (fail2ban, Python) kurulmaz —
izleyici panelin kendi binary'sindedir.

- İzlenen: **sshd** (hatalı parola, geçersiz kullanıcı, azami deneme aşımı, preauth
  kopmaları), **dovecot** (başarısız giriş), **postfix** (SASL / SMTP AUTH), **pure-ftpd**.
- Varsayılan: 10 dakikada 5 başarısız deneme → 60 dakika ban. Üçü de ayarlanabilir.
- **Varsayılan KAPALI** — açmadığınız sürece hiçbir davranış değişmez.
- Otomatik banlar elle eklenen kurallarla aynı tabloda tutulur: güvenlik duvarı ekranında
  "Otomatik" rozetiyle ve bitiş saatiyle görünür, tek tek veya topluca kaldırılabilir.
- Kilitlenme korumaları: izin listesindeki IP/CIDR'ler, sunucunun kendi adresleri,
  loopback ve link-local **asla** engellenmez; banlar sürelidir ve süresi dolan kural
  anında etkisiz kalır; nftables'ta `established,related accept` en üstte olduğu için
  açık SSH oturumları kopmaz.

**Yönetim API'si — YENİ.** Panelin yaptığı her şey HTTP üzerinden de yapılabilir; arayüzün
kullandığı API'nin aynısıdır, kısıtlı bir alt küme değil. Belgeler: **`docs/API.md`**.

- Kişisel erişim token'ları: **Profil ve Tercihler → API Token'ları**. Ham token yalnız bir
  kez gösterilir; sunucuda SHA-256 özeti saklanır.
- **Token ayrı bir izin sistemi değildir, sahibinin kimliğidir.** İstek, sahibi oturum
  açmış gibi işlenir ve mevcut yetki katmanından (AdminOnly / BayiVeUstu / MusteriScope /
  KapsamSQL) geçer. Bayinin token'ı bayiden fazlasını yapamaz; rol değişince yetki de
  değişir; hesap askıya alınırsa token çalışmaz; token iptal edilirse anında geçersizdir.
- Token başına son kullanım zamanı ve IP kaydedilir; isteğe bağlı son kullanma tarihi
  verilebilir. Hesap başına en fazla 20 token.
- API token'larına 2FA ve boşta oturum zaman aşımı uygulanmaz (ikisi de interaktif oturum
  kuralıdır) — bu, `docs/API.md` içinde açıkça belirtilmiştir.

migrations: **0067** (otomatik ban), **0068** (api_tokenlari).

## 0.6.x — Yedekleme, oturum güvenliği ve arayüz sadeleştirme

**0.6.5** (2026-08-18)
- **Düzeltme — plan kaynak limitleri artık anında uygulanıyor.** Bir hizmet planının
  CPU/RAM/görev, disk G/Ç, XFS kota veya MySQL Governor limitlerini değiştirdiğinizde bu
  değerler o plandaki mevcut domainlere **yalnızca panel yeniden başlarken** iniyordu
  (`HealTenantFPM`); yönetici planı kaydedip "hiçbir şey değişmedi" görüyordu. Artık plan
  kaydedilir kaydedilmez arka planda uygulanıyor — WAF ayarında zaten var olan desenin aynısı.
  Uygulama `LimitleriReAssert` üzerinden yapılır: slice'a `systemctl set-property --runtime`
  ile canlı yazar, **çalışan süreçleri öldürmez**, idempotenttir.
- README (tr+en) yeniden konumlandırıldı: **ücretsiz paneller arasındaki yeri** ve asıl
  farklılaştırıcısı olan **kaynak izolasyonu katmanı** (CloudLinux CageFS/LVE/MySQL Governor
  muadilleri) en üste taşındı; hangi katmanın hangi çekirdek aracıyla kurulduğu tabloya döküldü.
- README'ye **"Şu an yapmadıklarımız"** bölümü eklendi: Debian/Ubuntu, otomatik saldırı
  engelleme, kapsamlı REST API, Node.js/Python, slave DNS, WordPress dışı uygulama kurucu.
- **"Her zaman ücretsiz"** taahhüdü yazıldı: pro sürüm, özellik kilidi, lisans anahtarı ve
  kullanıcı/domain sınırı yok; MIT. WHMCS modülünün neden planlanmadığı açıklandı.
- AlmaLinux 9.4+ desteği README'de görünür hâle getirildi (0.5.24'ten beri vardı, yalnız
  "AlmaLinux 10" yazıyordu). Disk kotası için XFS gereksinimi sistem gereksinimlerine eklendi.

**0.6.4** (2026-08-18)
- README'ye **"Kimlik doğrulama ve hesap modeli"** bölümü eklendi: `root` parolasının neden
  `/etc/shadow`'da tutulduğu (kilitlenmeye karşı kurtarma yolu) ve günlük yönetim için
  root'tan bağımsız, kendi bcrypt parolası olan **yönetici hesabı** açmanın nasıl yapıldığı anlatıldı.
- `root` ile giriş yapan yöneticiye **Kullanıcılar** ekranında kendi panel hesabını açmasını
  öneren, kapatılabilir bilgi kutusu eklendi (özellik zaten vardı, keşfedilebilir değildi).
- README'deki hatalı **"PAM ile doğrulanır"** ifadesi düzeltildi — `root` girişi PAM ile değil,
  `/etc/shadow` hash'i üzerinden (yescrypt native Go) doğrulanıyor.
- Panelin **0.x beta** durumu ve eksik özellikleri (WHMCS modülü, kapsamlı REST API,
  Debian/Ubuntu desteği, fail2ban, slave DNS) README'de açıkça belirtildi.
- Bu dosya (CHANGELOG.md) eklendi.

**0.6.3** (2026-08-18)
- Dosya Yöneticisi'nde üstteki yol satırı klasör gezinirken güncellenmiyordu; artık
  bulunduğunuz dizini canlı gösteriyor.
- Domain sayfasındaki "Yapılandırma" kartına varsayılan dosya yolu eklendi.
- **SSH Erişimi'ne anahtar çifti üretme geldi**: panel ed25519 anahtarı üretir, genel
  anahtarı `authorized_keys`'e ekler; özel anahtar sunucuda saklanmaz, yalnızca bir kez
  indirmeniz için gösterilir.
- Domain sayfasındaki sekme çubuğu kaldırıldı, yerine "Hızlı Linkler" çubuğu eklendi.
  Ana panoya eksik olan Apache & Nginx kartı eklendi.

**0.6.2** (2026-08-18)
- Sürüm güncelleme bildirimi tek bir başlık çubuğuna indirildi (önem derecesine göre
  renklenir, uzun duyuru metni okla açılır). Mobilde ekranı kaplama sorunu giderildi.

**0.6.1** (2026-08-17)
- **Güvenlik:** panel vhost'u elle özelleştirilmiş kurulumlarda "no-cache heal" bloğu
  CSP'ye `unsafe-inline`/`unsafe-eval` geri sokuyordu; düzeltildi ve CI testine bağlandı.
- **Güvenlik:** subdomain / ek alan adı / webmail vhost'ları artık ana domainle aynı
  güvenlik header setini alıyor (önceden CSP/HSTS/Referrer-Policy yoktu).
- `sanalcp-optimize` sysctl ayarı yapıyor; MariaDB `buffer_pool` ve nginx
  `worker_connections` elle yükseltilmiş değerin altına düşürülmüyor.
- Boşta oturum zaman aşımı eklendi (varsayılan kapalı).

**0.6.0** (2026-08-12)
- Yedekleme: toplu yedekleme düğmesi düzeltildi, manuel saklama süresi ve toplu
  temizlik eklendi.

---

## 0.5.x — Çok kullanıcılı model, e-posta olgunlaşması, AlmaLinux 9 desteği

- **0.5.29** — Go 1.24 ile derlenmiş release.
- **0.5.28** — WordPress kurulumunda parolaların komut satırına (process listesi) düşmesi engellendi.
- **0.5.24 – 0.5.27** — AlmaLinux 9.4 / 9.8 kurulum desteği; canlı testte bulunan kurulum
  hataları ve reboot sonrası panele erişilememe sorunu düzeltildi.
- **0.5.21 – 0.5.23** — TailAdmin tabanlı arayüz yenilemesi, admin veritabanı işlemleri,
  2FA kodunda otomatik gönderim, altbilgide sürüm bilgisi.
- **0.5.14 – 0.5.20** — Sahiplik zinciri (hesap anında oluşur, domain devri arayüzden),
  site tipi seçimi, SSL rozetinin üç duruma ayrılması (self-signed artık kırmızı),
  domain oluştururken bayi seçimi, alt alan adı iyileştirmeleri.
- **0.5.6 – 0.5.13** — Dosya yöneticisi symlink saldırılarına karşı sertleştirildi;
  panel nginx yapılandırması kendi kendini güncelleyebilir hale getirildi; e-posta
  hizmeti için ayrı "geçici kapat" ve "kapat ve sil" akışları.
- **0.5.0 – 0.5.5** — Webmail müşterinin kendi alan adından sunulmaya başlandı,
  Dovecot PAM passdb kapatılarak webmail yavaşlığı giderildi; SSH port 22, Redis,
  yüksek paranoyalı WAF ve antivirüs taraması için kaynak/güvenlik uyarıları.

---

## 0.4.x — E-posta barındırma ve DNS olgunlaşması

- Webmail (Roundcube) erişimi ve DNS doğrulama paneli; webmail'den gönderim sorunları
  giderildi, SMTP onarımı panel açılışına taşındı.
- DNS: zone içi nameserver'lar için glue A kayıtlarının korunması/üretilmesi, domain
  oluşturma penceresinde nameserver gösterimi.

---

## 0.3.x ve öncesi — Temel altyapı, güvenlik sertleştirme ve izolasyon

Bu dönem panelin çekirdeğinin kurulduğu ve en yoğun güvenlik çalışmasının yapıldığı
aşamadır (14 Temmuz 2026 – ilk yayın).

**Kiracı (tenant) izolasyonu — CloudLinux muadili katman**
- Domain başına ayrı Linux kullanıcısı, ayrı PHP-FPM havuzu, `open_basedir`,
  `disable_functions`, kiracıya ait `session.save_path` / `upload_tmp_dir` (CageFS eşdeğeri).
- Plan tabanlı kaynak limitleri: CPU/bellek, mutlak disk G/Ç ve IOPS sınırları (LVE eşdeğeri).
- MySQL Governor eşdeğeri veritabanı limitleri (kernel modülü gerektirmeden, native MariaDB).
- Per-tenant XFS disk + inode kotası.
- "Ek direktifler" alanı allowlist'ten geçer: `php_admin_*`, `user`, `group`,
  `open_basedir`, `disable_functions` müşteri tarafından ezilemez.

**Güvenlik sertleştirme turları**
- phpMyAdmin IDOR / kırık nesne yetkilendirmesi (OWASP A01) düzeltmesi.
- nginx yapılandırma enjeksiyonu, DNS ve FTP satır enjeksiyonu, JWT CVE'si.
- `unzip`/`tar`/geri yükleme jail-escape kapatıldı; dosya yöneticisinde TOCTOU
  symlink güvenliği (`openat2`/`*at` çağrıları).
- WordPress veritabanı işlemlerinde kiracılar arası drop koruması.
- Askıya alma (suspend) bypass'ı, yükleme kaynaklı DoS, DNS AXFR kilidi, opt-in DNSSEC,
  FTP-TLS sertifika zorunluluğu.
- Giriş kaba-kuvvet koruması (IP başına kayan pencere + kademeli gecikme + kilit),
  native yescrypt doğrulama, 2FA replay koruması, spoof edilemez istemci IP tespiti.

**Çekirdek özellikler**
- Tek satır kurulum (`curl | bash`), tam otomatik AlmaLinux kurulumu.
- Rol tabanlı yetkilendirme (yönetici / bayi / müşteri), çok kullanıcılı giriş,
  bayi kotaları ve zincirleme askıya alma; yatay/dikey yetki regresyon test paketi.
- Native e-posta barındırma: Postfix + Dovecot + OpenDKIM + Roundcube, otomatik
  DKIM/SPF/DMARC, yönlendirme (forwarder) ve catch-all.
- WAF: ModSecurity v3 + OWASP CRS (plan ve domain bazlı, opt-in).
- cPanel hesap aktarımı (`cpmove` arşivi) ve çoklu veritabanı aktarımı.
- Site kullanıcısı için CLI: `db:export`, `db:import`, `cache:purge` (yalnızca
  127.0.0.1 dinleyen ikinci listener + bearer token).
- Özel (ham) nginx vhost modu — `nginx -t` doğrulamasından geçmeden canlıya uygulanmaz.
- Panel için özel alan adı + otomatik Let's Encrypt; port yazmadan `https://<domain>` erişimi.
- Sürükle-bırak pano widget düzeni, CVE/KernelCare güvenlik açığı widget'ı,
  tam duyarlı (responsive) mobil arayüz.
- Günlük panel veritabanı yedeği ve güncellemede fail-closed dump; güncelleme
  başarısız olursa binary + veritabanı otomatik geri alınır.
