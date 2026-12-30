// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

// The speech model is downloaded once and kept in a "models" folder next to the program.
package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	wininet       = syscall.NewLazyDLL("wininet.dll")
	pInetOpen     = wininet.NewProc("InternetOpenW")
	pInetOpenURL  = wininet.NewProc("InternetOpenUrlW")
	pInetRead     = wininet.NewProc("InternetReadFile")
	pInetClose    = wininet.NewProc("InternetCloseHandle")
	pHTTPQuery    = wininet.NewProc("HttpQueryInfoW")
	downloading   atomic.Bool
	downloaded    atomic.Int64
	downloadError = make(chan error, 1)
)

// modelDirs lists where models may live: the configured folder, then the fallback in AppData.
func modelDirs() []string {
	dirs := []string{cfg.modelsPath(exeDir)}
	if base, err := os.UserCacheDir(); err == nil {
		dirs = append(dirs, filepath.Join(base, "MK-Type-Auto", "models"))
	}
	return dirs
}

func writable(dir string) bool {
	if os.MkdirAll(dir, 0o755) != nil {
		return false
	}
	f, err := os.CreateTemp(dir, "test-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// gunzip writes the content of src to dst, through a temporary file.
func gunzip(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	zr, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	out, err := os.Create(dst + ".tmp")
	if err != nil {
		return err
	}
	_, err = io.Copy(out, zr)
	if e := out.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(dst + ".tmp")
		return err
	}
	return os.Rename(dst+".tmp", dst)
}

// findModel returns the folder holding all model files. Manually copied .gz files are unpacked.
func findModel() (string, bool) {
	for _, dir := range modelDirs() {
		ok := true
		for _, m := range cfg.selectedModel().files() {
			p := filepath.Join(dir, m.Name)
			if _, err := os.Stat(p); err != nil && gunzip(p+".gz", p) != nil {
				ok = false
				break
			}
		}
		if ok {
			return dir, true
		}
	}
	return "", false
}

// download fetches url into path using the Windows proxy settings.
func download(url, path string, m ModelFile) error {
	session, _, _ := pInetOpen.Call(ptr(u16("MK-Type-Auto")), 0 /*PRECONFIG*/, 0, 0, 0)
	if session == 0 {
		return errors.New("اتصال اینترنت در دسترس نیست")
	}
	defer pInetClose.Call(session)
	// reload, no cache, secure
	h, _, _ := pInetOpenURL.Call(session, ptr(u16(url)), 0, 0, 0x80000000|0x04000000|0x00800000, 0)
	if h == 0 {
		return errors.New("اتصال به سرور برقرار نشد")
	}
	defer pInetClose.Call(h)
	var status, size uint32 = 0, 4
	pHTTPQuery.Call(h, 19|0x20000000 /*status code as number*/, ptr(&status), ptr(&size), 0)
	if status != 200 {
		return fmt.Errorf("سرور خطای %d برگرداند", status)
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	sum := sha256.New()
	buf := make([]byte, 64<<10)
	var total int64
	for {
		var n uint32
		ok, _, _ := pInetRead.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), ptr(&n))
		if ok == 0 {
			return errors.New("دانلود قطع شد")
		}
		if n == 0 {
			break
		}
		if _, err := out.Write(buf[:n]); err != nil {
			return err
		}
		sum.Write(buf[:n])
		total += int64(n)
		downloaded.Add(int64(n))
		if m.Size > 0 && total > m.Size {
			break
		}
	}
	if (m.Size > 0 && total != m.Size) || (m.SHA256 != "" && hex.EncodeToString(sum.Sum(nil)) != m.SHA256) {
		return errors.New("فایل دریافت‌شده کامل یا سالم نیست")
	}
	return out.Close()
}

func downloadModel(dir string, spec ModelSpec) error {
	for _, m := range spec.files() {
		final := filepath.Join(dir, m.Name)
		if _, err := os.Stat(final); err == nil {
			downloaded.Add(m.Size)
			continue
		}
		if m.URL == "" {
			return fmt.Errorf("برای %s آدرس دانلودی ثبت نشده است", m.Name)
		}
		part := final + ".part"
		if err := download(m.URL, part, m); err != nil {
			os.Remove(part)
			return err
		}
		err := gunzip(part, final)
		os.Remove(part)
		if err != nil {
			return err
		}
	}
	return nil
}

func modelSize() (n int64) {
	for _, m := range cfg.selectedModel().files() {
		n += m.Size
	}
	return
}

func modelStatus() string {
	if downloading.Load() {
		return fmt.Sprintf("در حال دانلود %d%%", downloaded.Load()*100/max(modelSize(), 1))
	}
	if _, ok := findModel(); ok {
		return "آماده"
	}
	return "دانلود"
}

// offerModel asks before downloading; progress is shown in settings and on the tray icon.
func offerModel() {
	if downloading.Load() {
		openSettings()
		return
	}
	if _, ok := findModel(); ok {
		return
	}
	spec := cfg.selectedModel()
	question := fmt.Sprintf("برای گفتار به متن، مدل «%s» (حدود %d مگابایت) یک بار دانلود می‌شود. الان دانلود شود؟", spec.Title, modelSize()/1000000)
	yes, _, _ := pMessageBox.Call(0, ptr(u16(question)),
		ptr(u16("MK-Type-Auto")), 0x4|0x20|0x10000|0x180000) // yes/no, question, foreground, RTL
	if yes != 6 || !downloading.CompareAndSwap(false, true) {
		return
	}
	var dir string
	for _, d := range modelDirs() {
		if writable(d) {
			dir = d
			break
		}
	}
	if dir == "" {
		downloading.Store(false)
		message("پوشه‌ای برای ذخیره مدل پیدا نشد.")
		return
	}
	downloaded.Store(0)
	go func() { downloadError <- downloadModel(dir, spec) }()
	pSetTimer.Call(mainWnd, 5, 300, 0)
	openSettings()
}

func downloadTimer() {
	select {
	case err := <-downloadError:
		pKillTimer.Call(mainWnd, 5)
		downloading.Store(false)
		tray(1)
		if err != nil {
			spec := cfg.selectedModel()
			message("دانلود مدل ناموفق بود: " + err.Error() + "\nمی‌توانید دوباره امتحان کنید، یا فایل‌ها را دستی در این پوشه بگذارید:\n" +
				cfg.modelsPath(exeDir) + "\n" + spec.Model.URL + "\n" + spec.VAD.URL)
		} else {
			message("مدل آماده است. با " + hotKeysVoice[cfg.VoiceKey].Name + " صحبت را شروع کنید.")
		}
	default:
		tray(1)
	}
	if settingsWnd != 0 {
		pInvalidateRect.Call(settingsWnd, 0, 0)
	}
}
