// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "strconv"

var settingsWnd uintptr

var (
	pSaveDC            = gdi32.NewProc("SaveDC")
	pRestoreDC         = gdi32.NewProc("RestoreDC")
	pIntersectClipRect = gdi32.NewProc("IntersectClipRect")
)

type hit struct {
	r  rect
	do func()
}

var hits []hit

// Two columns under a full-width theme picker; the right one is read first.
const settingsW, settingsH = 880, 604

// settingsDPI is lowered on small screens so the whole window stays visible.
var settingsDPI = 96

func dp(v int) int { return v * settingsDPI / 96 }

func onOff(b bool) string {
	if b {
		return "روشن"
	}
	return "خاموش"
}

func drawSettings(dc uintptr, w, h int) {
	t := currentTheme(cfg.Theme)
	hits = hits[:0]
	m := dp(24)
	text(dc, "تنظیمات "+appName, rc(m, dp(10), w-m, dp(54)), dp(22), true, t.Fg, alignRight)
	button := func(r rect, label string, on bool, do func()) {
		fill, fg, border := t.Bg, t.Fg, t.Border
		if on {
			fill, fg, border = t.Accent, t.AccentFg, t.Accent
		}
		box(dc, r, dp(12), fill, border)
		text(dc, label, r, dp(14), on, fg, alignCenter)
		hits = append(hits, hit{r, do})
	}
	y := dp(60)
	text(dc, "تم", rc(m, y, w-m, y+dp(26)), dp(15), true, t.Dim, alignRight)
	y += dp(32)
	n, tg := len(themes), dp(8)
	bw := (w - 2*m - (n-1)*tg) / n
	for i := range themes {
		th := currentTheme(i)
		x := w - m - (i+1)*bw - i*tg
		r := rc(x, y, x+bw, y+dp(38))
		if i == cfg.Theme {
			box(dc, rc(x-3, y-3, x+bw+3, y+dp(38)+3), dp(16), t.Accent, t.Accent)
		}
		box(dc, r, dp(12), th.Bg, th.Border)
		box(dc, rc(x+dp(12), y+dp(13), x+dp(24), y+dp(25)), dp(12), th.Accent, th.Accent)
		text(dc, th.Name, r, dp(14), false, th.Fg, alignCenter)
		hits = append(hits, hit{r, func() { cfg.Theme = i }})
	}
	y += dp(62)

	gap := dp(40)
	colW := (w - 2*m - gap) / 2
	top, left := y, m
	column := func(x int, title string) {
		left, y = x, top
		text(dc, title, rc(x, y, x+colW, y+dp(26)), dp(15), true, t.Dim, alignRight)
		box(dc, rc(x, y+dp(29), x+colW, y+dp(29)+1), 0, t.Border, t.Border)
		y += dp(40)
	}
	row := func(label string) rect {
		r := rc(left, y, left+dp(190), y+dp(28))
		text(dc, label, rc(left+dp(200), y, left+colW, y+dp(28)), dp(15), false, t.Fg, alignRight)
		y += dp(34)
		return r
	}
	stepper := func(label, value string, step func(int)) {
		r := row(label)
		button(rect{r.L, r.T, r.L + int32(dp(40)), r.B}, "−", false, func() { step(-1) })
		text(dc, value, r, dp(15), true, t.Fg, alignCenter)
		button(rect{r.R - int32(dp(40)), r.T, r.R, r.B}, "+", false, func() { step(1) })
	}
	toggle := func(label string, v *bool) {
		button(row(label), onOff(*v), *v, func() { *v = !*v })
	}

	// Right column: appearance, keys and typing.
	column(m+colW+gap, "ظاهر و تایپ")
	stepper("اندازه منو", strconv.Itoa(cfg.Size)+"%", func(d int) { cfg.Size += 10 * d })
	stepper("تعداد پیشنهادها", strconv.Itoa(cfg.Count), func(d int) { cfg.Count += d })
	button(row("کلید تکمیل"), acceptKeys[cfg.Accept].Name, false, func() { cfg.Accept = (cfg.Accept + 1) % len(acceptKeys) })
	button(row("شورتکات فعال/غیرفعال"), hotKeys[cfg.HotKey].Name, false, func() {
		cfg.HotKey = (cfg.HotKey + 1) % len(hotKeys)
		registerHotKey()
	})
	toggle("فاصله بعد از تکمیل", &cfg.Space)
	toggle("یادگیری از تایپ من", &cfg.Learn)
	toggle("پیشنهاد کلمه بعدی", &cfg.NextWord)
	button(row("کلمات آموخته‌شده"), "پاک کردن", false, func() {
		engine.ClearUser()
		engine.SaveUser(userPath)
	})
	auto := autostartOn()
	button(row("اجرا همراه ویندوز"), onOff(auto), auto, func() { setAutostart(!auto) })
	bottom := y

	// Left column: speech, with the menu preview under it.
	column(m, "گفتار به متن")
	button(row("کلید گفتار به متن"), hotKeysVoice[cfg.VoiceKey].Name, false, func() {
		cfg.VoiceKey = (cfg.VoiceKey + 1) % len(hotKeysVoice)
		registerVoiceKey()
	})
	button(row("مدل گفتار"), cfg.selectedModel().Title, false, nextModel)
	button(row("وضعیت مدل"), modelStatus(), false, offerModel)
	button(row("پوشه مدل‌ها"), cfg.ModelsDir, false, chooseModelsDir)
	toggle("تایپ فوری گفتار", &cfg.Instant)
	y += dp(6)
	text(dc, "پیش‌نمایش منو", rc(m, y, m+colW, y+dp(26)), dp(14), true, t.Dim, alignRight)
	y += dp(28)
	// A menu scaled larger than the free space is clipped to this column.
	sample := []string{"سلام", "سلامت", "سلامتی"}
	mw, _ := menuSize(len(sample))
	saved, _, _ := pSaveDC.Call(dc)
	pIntersectClipRect.Call(dc, uintptr(m), uintptr(y), uintptr(m+colW), uintptr(max(bottom, h-dp(60))))
	drawMenu(dc, m+max(0, (colW-mw)/2), y, mw, sample, 0)
	pRestoreDC.Call(dc, saved)

	// Footer.
	foot := h - dp(56)
	box(dc, rc(0, foot, w, h), 0, t.Bg, t.Bg)
	box(dc, rc(m, foot, w-m, foot+1), 0, t.Border, t.Border)
	text(dc, "سازنده: "+author+"  |  نسخه "+version, rc(m, foot+dp(6), w-m, foot+dp(28)), dp(13), false, t.Fg, alignCenter)
	link := rc(m, foot+dp(29), w-m, foot+dp(50))
	text(dc, authorURL, link, dp(13), true, t.Accent, alignCenter)
	hits = append(hits, hit{link, func() { openURL(authorURL) }})
}

func openSettings() {
	if settingsWnd == 0 {
		metrics := user32.NewProc("GetSystemMetrics")
		screenW, _, _ := metrics.Call(0)
		screenH, _, _ := metrics.Call(1)
		settingsDPI = min(systemDPI, (int(screenH)-90)*96/settingsH, (int(screenW)-40)*96/settingsW)
		r := rc(0, 0, dp(settingsW), dp(settingsH))
		const style = 0x00C00000 | 0x00080000 | 0x00020000 // caption, sysmenu, minimize
		pAdjustWindowRect.Call(ptr(&r), style, 0)
		settingsWnd, _, _ = pCreateWindowEx.Call(0, ptr(u16("MKTypeSettings")), ptr(u16("MK-Type-Auto")), style,
			uintptr(max(0, (int(screenW)-int(r.R-r.L))/2)), 20, uintptr(r.R-r.L), uintptr(r.B-r.T), 0, 0, instance, 0)
	}
	resetWord()
	pShowWindow.Call(settingsWnd, 5)
	pSetForeground.Call(settingsWnd)
}

func settingsProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		paint(hwnd, currentTheme(cfg.Theme).Bg, func(dc uintptr, w, h int) { drawSettings(dc, w, h) })
		return 0
	case wmLButtonUp:
		x, y := int32(int16(lp)), int32(int16(lp>>16))
		for _, h := range hits {
			if x >= h.r.L && x < h.r.R && y >= h.r.T && y < h.r.B {
				h.do()
				cfg.fix()
				cfg.save(configPath)
				pInvalidateRect.Call(hwnd, 0, 0)
				break
			}
		}
		return 0
	case wmClose:
		pShowWindow.Call(hwnd, 0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}
