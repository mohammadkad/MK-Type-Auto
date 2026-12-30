// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

// MK-Type-Auto: Persian word completion for every Windows application.
package main

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

//go:embed assets/words.tsv
var wordsData []byte

//go:embed assets/Vazirmatn-Regular.ttf
var fontRegular []byte

//go:embed assets/Vazirmatn-Bold.ttf
var fontBold []byte

var (
	cfg                  Config
	engine               *Engine
	enabled              = true
	mainWnd, instance    uintptr
	systemDPI            = 96
	configPath, userPath string
	iconOn, iconOff      uintptr
	taskbarCreated       uintptr
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const hkcu = uintptr(0x80000001)

func autostartOn() bool {
	r, _, _ := pRegGetValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("MK-Type-Auto")), 2 /*RRF_RT_REG_SZ*/, 0, 0, 0)
	return r == 0
}

func setAutostart(on bool) {
	if !on {
		pRegDeleteKeyValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("MK-Type-Auto")))
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	v, _ := syscall.UTF16FromString(`"` + exe + `"`)
	pRegSetKeyValue.Call(hkcu, ptr(u16(runKey)), ptr(u16("MK-Type-Auto")), 1, ptr(&v[0]), uintptr(len(v)*2))
}

func makeIcon(color uint32) uintptr {
	screen, _, _ := pGetDC.Call(0)
	dc, _, _ := pCreateCompatDC.Call(screen)
	bmp, _, _ := pCreateCompatBmp.Call(screen, 32, 32)
	old, _, _ := pSelectObject.Call(dc, bmp)
	box(dc, rc(0, 0, 32, 32), 0, color, color)
	text(dc, "MK", rc(0, 0, 32, 32), 17, true, 0xFFFFFF, alignCenter)
	pSelectObject.Call(dc, old)
	var bits [128]byte // all zero mask: fully opaque
	mask, _, _ := pCreateBitmap.Call(32, 32, 1, 1, ptr(&bits[0]))
	ii := iconInfo{FIcon: 1, Mask: mask, Color: bmp}
	ic, _, _ := pCreateIcon.Call(ptr(&ii))
	pDeleteObject.Call(bmp)
	pDeleteObject.Call(mask)
	pDeleteDC.Call(dc)
	pReleaseDC.Call(0, screen)
	return ic
}

func tray(action uintptr) {
	n := notifyIconData{Hwnd: mainWnd, ID: 1, Flags: 1 | 2 | 4, CallbackMessage: wmApp + 1, Icon: iconOn}
	n.Size = uint32(unsafe.Sizeof(n))
	tip := appName + " " + version + " — فعال"
	if !enabled {
		n.Icon, tip = iconOff, "MK-Type-Auto — غیرفعال"
	}
	if downloading.Load() {
		tip = "MK-Type-Auto — مدل: " + modelStatus()
	}
	s, _ := syscall.UTF16FromString(tip)
	copy(n.Tip[:], s)
	pNotifyIcon.Call(action, ptr(&n))
}

func toggle() {
	enabled = !enabled
	clear(swallowed)
	resetWord()
	tray(1)
}

func registerHotKey() {
	pUnregisterHotKey.Call(mainWnd, 1)
	h := hotKeys[cfg.HotKey]
	if r, _, _ := pRegisterHotKey.Call(mainWnd, 1, uintptr(h.Mod|0x4000), uintptr(h.Key)); r == 0 {
		message("شورتکات " + h.Name + " توسط برنامه دیگری گرفته شده است. از تنظیمات یکی دیگر انتخاب کنید.")
	}
}

func registerVoiceKey() {
	pUnregisterHotKey.Call(mainWnd, 2)
	h := hotKeysVoice[cfg.VoiceKey]
	if r, _, _ := pRegisterHotKey.Call(mainWnd, 2, uintptr(h.Mod|0x4000), uintptr(h.Key)); r == 0 {
		message("شورتکات گفتار " + h.Name + " توسط برنامه دیگری گرفته شده است. از تنظیمات یکی دیگر انتخاب کنید.")
	}
}

func openURL(url string) {
	shell32.NewProc("ShellExecuteW").Call(0, ptr(u16("open")), ptr(u16(url)), 0, 0, 1)
}

func message(s string) {
	pMessageBox.Call(0, ptr(u16(s)), ptr(u16("MK-Type-Auto")), 0x40|0x180000) // info, RTL reading
}

func trayMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	add := func(id int, s string) { pAppendMenu.Call(m, 0, uintptr(id), ptr(u16(s))) }
	state := "غیرفعال کردن"
	if !enabled {
		state = "فعال کردن"
	}
	add(1, state+"\t"+hotKeys[cfg.HotKey].Name)
	add(4, "گفتار به متن\t"+hotKeysVoice[cfg.VoiceKey].Name)
	add(2, "تنظیمات…")
	add(3, "خروج")
	var p point
	pGetCursorPos.Call(ptr(&p))
	pSetForeground.Call(mainWnd)
	id, _, _ := pTrackPopupMenu.Call(m, 0x100|0x8000 /*RETURNCMD, RTL*/, uintptr(p.X), uintptr(p.Y), 0, mainWnd, 0)
	pDestroyMenu.Call(m)
	switch id {
	case 1:
		toggle()
	case 2:
		openSettings()
	case 3:
		pDestroyWindow.Call(mainWnd)
	case 4:
		// The text goes wherever the cursor is when transcription finishes.
		toggleVoice()
	}
}

func mainProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmHotKey:
		if wp == 2 {
			toggleVoice()
		} else {
			toggle()
		}
		return 0
	case wmApp + 1: // tray icon
		if lp == wmRButtonUp {
			trayMenu()
		} else if lp == wmLButtonUp {
			openSettings()
		}
		return 0
	case wmApp + 2:
		doAccept(int(wp))
		return 0
	case wmApp + 3: // a second copy was started
		openSettings()
		return 0
	case wmApp + 4:
		if voice.state == voiceRecording {
			toggleVoice()
		}
		return 0
	case wmTimer:
		if wp == 5 {
			downloadTimer()
			return 0
		}
		if wp != 2 {
			voiceTimer(wp)
			return 0
		}
		engine.SaveUser(userPath)
		return 0
	case wmDestroy:
		if voice.state == voiceRecording {
			closeMicrophone()
		}
		if voice.state == voiceIdle {
			stopRecognizer()
		}
		engine.SaveUser(userPath)
		tray(2)
		pPostQuitMessage.Call(0)
		return 0
	}
	if msg == taskbarCreated && msg != 0 { // Explorer restarted
		tray(0)
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func popupTimerProc(hwnd, msg, wp, lp uintptr) uintptr {
	if msg == wmTimer {
		pKillTimer.Call(hwnd, 1)
		showPopup()
		return 0
	}
	return popupProc(hwnd, msg, wp, lp)
}

func register(name string, proc func(hwnd, msg, wp, lp uintptr) uintptr) {
	cur, _, _ := pLoadCursor.Call(0, 32512)
	wc := wndClassEx{WndProc: syscall.NewCallback(proc), Instance: instance, ClassName: u16(name), Cursor: cur}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(ptr(&wc))
}

func main() {
	runtime.LockOSThread() // hooks and windows belong to this thread

	_, _, mutexErr := pCreateMutex.Call(0, 0, ptr(u16("MK-Type-Auto-single")))
	if mutexErr == syscall.ERROR_ALREADY_EXISTS {
		h, _, _ := user32.NewProc("FindWindowW").Call(ptr(u16("MKTypeMain")), 0)
		if h != 0 {
			pPostMessage.Call(h, wmApp+3, 0, 0)
		}
		return
	}
	if pSetDpiContext.Find() == nil {
		pSetDpiContext.Call(^uintptr(1)) // system DPI aware
	}
	if pGetDpiForSystem.Find() == nil {
		d, _, _ := pGetDpiForSystem.Call()
		systemDPI = int(d)
	}
	pCoInitialize.Call(0)

	initPaths()
	_, statErr := os.Stat(configPath)
	first := statErr != nil
	cfg = loadConfig(configPath)
	cfg.save(configPath) // the file always lists every setting and model

	engine = NewEngine()
	// Personal words: one per line, loaded first so they win over the built-in list.
	if f, err := os.Open(filepath.Join(dataDir, "mywords.txt")); err == nil {
		engine.Load(f, 5000)
		f.Close()
	}
	engine.Load(bytes.NewReader(wordsData), 1)
	engine.LoadUser(userPath)

	for _, f := range [][]byte{fontRegular, fontBold} {
		var n uint32
		pAddFontMem.Call(ptr(&f[0]), uintptr(len(f)), 0, ptr(&n))
	}

	instance, _, _ = pGetModuleHandle.Call(0)
	register("MKTypeMain", mainProc)
	register("MKTypePopup", popupTimerProc)
	register("MKTypeSettings", settingsProc)
	mainWnd, _, _ = pCreateWindowEx.Call(0, ptr(u16("MKTypeMain")), ptr(u16("MK-Type-Auto")), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	// topmost, tool window, never activated
	popup.hwnd, _, _ = pCreateWindowEx.Call(0x8|0x80|0x08000000, ptr(u16("MKTypePopup")), 0, 0x80000000,
		0, 0, 10, 10, 0, 0, instance, 0)

	iconOn, iconOff = makeIcon(0x6C7BFF), makeIcon(0x8A8F9C)
	taskbarCreated, _, _ = user32.NewProc("RegisterWindowMessageW").Call(ptr(u16("TaskbarCreated")))
	tray(0)
	registerHotKey()
	registerVoiceKey()

	kh, _, _ := pSetHook.Call(13, syscall.NewCallback(keyboardProc), instance, 0)
	mh, _, _ := pSetHook.Call(14, syscall.NewCallback(mouseProc), instance, 0)
	if kh == 0 {
		message("نصب هوک کیبورد ممکن نشد.")
		return
	}
	defer pUnhook.Call(kh)
	defer pUnhook.Call(mh)
	pSetTimer.Call(mainWnd, 2, 60000, 0)

	if first {
		openSettings()
	}
	offerModel() // asks only while the model is missing
	var m msgT
	for {
		r, _, _ := pGetMessage.Call(ptr(&m), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(ptr(&m))
		pDispatchMessage.Call(ptr(&m))
	}
}
