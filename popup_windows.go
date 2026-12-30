// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "unsafe"

type popupState struct {
	hwnd    uintptr
	items   []string
	sel     int
	visible bool
	rowH    int
	pad     int
}

var popup popupState

func scaled(v int) int { return v * cfg.Size / 100 * systemDPI / 96 }

// drawMenu paints the suggestion list; it is also used for the preview in settings.
func drawMenu(dc uintptr, x, y, w int, items []string, sel int) (rowH, pad int) {
	t := currentTheme(cfg.Theme)
	rowH, pad = scaled(34), scaled(6)
	foot := scaled(22)
	h := len(items)*rowH + 2*pad + foot
	box(dc, rc(x, y, x+w, y+h), scaled(14), t.Bg, t.Border)
	for i, s := range items {
		top := y + pad + i*rowH
		fg, dim := t.Fg, t.Dim
		if i == sel {
			box(dc, rc(x+pad, top, x+w-pad, top+rowH), scaled(10), t.Accent, t.Accent)
			fg, dim = t.AccentFg, t.AccentFg
		}
		text(dc, s, rc(x+pad+scaled(28), top, x+w-pad-scaled(10), top+rowH), scaled(18), false, fg, alignRight)
		text(dc, faDigits(i+1), rc(x+pad+scaled(8), top, x+pad+scaled(26), top+rowH), scaled(12), false, dim, alignLeft)
	}
	fy := y + h - foot - scaled(2)
	text(dc, acceptKeys[cfg.Accept].Name+"  ↵", rc(x+pad+scaled(8), fy, x+w/2, fy+foot), scaled(11), false, t.Dim, alignLeft)
	text(dc, "MK-Type-Auto", rc(x+w/2, fy, x+w-pad-scaled(8), fy+foot), scaled(11), true, t.Accent, alignRight)
	return
}

func faDigits(n int) string { return string(rune('۰' + n%10)) }

func menuSize(n int) (int, int) { return scaled(230), n*scaled(34) + 2*scaled(6) + scaled(22) }

func showPopup() {
	if voice.state != voiceIdle {
		return
	}
	if len(popup.items) == 0 {
		hidePopup()
		return
	}
	w, h := menuSize(len(popup.items))
	placePopup(w, h)
}

// placePopup shows the popup window with the given size next to the text cursor.
func placePopup(w, h int) {
	fg, _, _ := pGetForeground.Call()
	var x, y, above int
	if c, ok := caretRect(fg); ok {
		x, y, above = int(c.R)-w+scaled(24), int(c.B)+scaled(6), int(c.T)-h-scaled(6)
	} else {
		// No caret reported by the app: use the last click inside this window, else its lower middle.
		var wr rect
		pGetWindowRect.Call(fg, ptr(&wr))
		p := lastClick
		if p.X <= wr.L || p.X >= wr.R || p.Y <= wr.T || p.Y >= wr.B {
			p = point{(wr.L + wr.R) / 2, wr.B - int32(h) - int32(scaled(60))}
		}
		x, y, above = int(p.X)-w/2, int(p.Y)+scaled(20), int(p.Y)-h-scaled(20)
	}
	at := point{int32(x + w/2), int32(y)}
	mon, _, _ := pMonitorFromPoint.Call(*(*uintptr)(unsafe.Pointer(&at)), 2)
	mi := monitorInfo{}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if ok, _, _ := pGetMonitorInfo.Call(mon, ptr(&mi)); ok != 0 {
		if y+h > int(mi.Work.B) {
			y = above
		}
		x = clamp(x, int(mi.Work.L), int(mi.Work.R)-w)
		y = clamp(y, int(mi.Work.T), int(mi.Work.B)-h)
	}
	r := scaled(14)
	rgn, _, _ := pCreateRoundRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(r), uintptr(r))
	pSetWindowRgn.Call(popup.hwnd, rgn, 1) // the system owns rgn from here
	pSetWindowPos.Call(popup.hwnd, ^uintptr(0) /*TOPMOST*/, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x10|0x40)
	pInvalidateRect.Call(popup.hwnd, 0, 0)
	popup.visible = true
}

func hidePopup() {
	popup.visible = false
	popup.items = nil
	popup.sel = 0
	pShowWindow.Call(popup.hwnd, 0)
}

func popupProc(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE: keep focus in the user's app
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		paint(hwnd, currentTheme(cfg.Theme).Bg, func(dc uintptr, w, h int) {
			if voice.state != voiceIdle {
				drawVoicePanel(dc, w, h)
				return
			}
			popup.rowH, popup.pad = drawMenu(dc, 0, 0, w, popup.items, popup.sel)
		})
		return 0
	case wmLButtonDown:
		y := int(int16(lp >> 16))
		if popup.rowH > 0 {
			if i := (y - popup.pad) / popup.rowH; y >= popup.pad && i < len(popup.items) {
				accept(i)
			}
		}
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}
