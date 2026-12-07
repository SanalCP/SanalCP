package provisioner

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	oturumTemizleAraligi = 6 * time.Hour
	oturumKucukBoyut     = 128
	oturumKucukYas       = 24 * time.Hour
	oturumMaksYas        = 14 * 24 * time.Hour
)

// EnsureTenantSessionDir: /home/<sk>/tmp/sessions dizinini 0750 ve tenant
// sahipliğiyle (idempotent) oluşturur. Oturumları upload_tmp_dir ve
// sys_temp_dir'den ayırır.
func EnsureTenantSessionDir(sk string) {
	home := filepath.Join("/home", sk)
	if _, err := os.Stat(home); err != nil {
		return
	}
	sessDir := filepath.Join(home, "tmp", "sessions")
	if err := os.MkdirAll(sessDir, 0750); err != nil {
		log.Printf("ensureTenantSessionDir %s: %v", sk, err)
		return
	}
	if uid, gid, err := uidGid(sk); err == nil {
		_ = os.Chown(filepath.Join(home, "tmp"), uid, gid)
		_ = os.Chown(sessDir, uid, gid)
	}
}

// OturumTemizleRun: tenant PHP oturum dosyalarını (/home/c_*/tmp ve
// /home/c_*/tmp/sessions altındaki sess_* dosyaları) periyodik olarak temizler.
// PHP GC (session.gc_probability=1) aktif olsa bile düşük trafikli sitelerde veya
// eski /tmp klasöründen kalan oturumların inode kotasını doldurmasını engeller.
func OturumTemizleRun(ctx context.Context) {
	t := time.NewTimer(5 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if n := oturumTemizleKoku("/home", time.Now()); n > 0 {
			log.Printf("oturum-temizle: %d eski PHP oturum dosyası temizlendi", n)
		}
		t.Reset(oturumTemizleAraligi)
	}
}

// oturumTemizleKoku: homeRoot altındaki tüm c_* hesaplarının tmp ve tmp/sessions
// dizinlerindeki eski sess_* düzenli dosyalarını (symlink takip etmeden) siler.
func oturumTemizleKoku(homeRoot string, simdi time.Time) int {
	entries, err := os.ReadDir(homeRoot)
	if err != nil {
		return 0
	}
	toplam := 0
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "c_") {
			continue
		}
		base := filepath.Join(homeRoot, e.Name())
		toplam += oturumDizinTemizle(filepath.Join(base, "tmp"), simdi)
		toplam += oturumDizinTemizle(filepath.Join(base, "tmp", "sessions"), simdi)
	}
	return toplam
}

func oturumDizinTemizle(dir string, simdi time.Time) int {
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return 0
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	silinen := 0
	for _, f := range files {
		name := f.Name()
		if !strings.HasPrefix(name, "sess_") {
			continue
		}
		p := filepath.Join(dir, name)
		info, err := os.Lstat(p)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		yas := simdi.Sub(info.ModTime())
		if yas >= oturumMaksYas || (info.Size() <= oturumKucukBoyut && yas >= oturumKucukYas) {
			if os.Remove(p) == nil {
				silinen++
			}
		}
	}
	return silinen
}
