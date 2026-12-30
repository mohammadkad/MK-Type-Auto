// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "unicode/utf16"

var fonts = map[[2]int]uintptr{}

func font(px int, bold bool) uintptr {
	w := 400
	if bold {
		w = 700
	}
	k := [2]int{px, w}
	if f, ok := fonts[k]; ok {
		return f
	}
	f, _, _ := pCreateFont.Call(uintptr(-px), 0, 0, 0, uintptr(w), 0, 0, 0,
		1 /*DEFAULT_CHARSET*/, 0, 0, 5 /*CLEARTYPE*/, 0, ptr(u16("Vazirmatn")))
	fonts[k] = f
	return f
}

func box(dc uintptr, r rect, radius int, fill, border uint32) {
	b, _, _ := pCreateSolidBrush.Call(colorref(fill))
	p, _, _ := pCreatePen.Call(0, 1, colorref(border))
	ob, _, _ := pSelectObject.Call(dc, b)
	op, _, _ := pSelectObject.Call(dc, p)
	pRoundRect.Call(dc, uintptr(r.L), uintptr(r.T), uintptr(r.R), uintptr(r.B), uintptr(radius), uintptr(radius))
	pSelectObject.Call(dc, ob)
	pSelectObject.Call(dc, op)
	pDeleteObject.Call(b)
	pDeleteObject.Call(p)
}

const (
	alignLeft   = 0x0
	alignCenter = 0x1
	alignRight  = 0x2
)

// text draws one line of right-to-left (or Latin) text, vertically centred.
func text(dc uintptr, s string, r rect, px int, bold bool, color uint32, align int) {
	u := utf16.Encode([]rune(s))
	if len(u) == 0 {
		return
	}
	old, _, _ := pSelectObject.Call(dc, font(px, bold))
	pSetBkMode.Call(dc, 1)
	pSetTextColor.Call(dc, colorref(color))
	flags := uintptr(0x20 | 0x4 | 0x800 | 0x8000 | align) // single line, vcenter, no prefix, ellipsis
	for _, c := range s {
		if isWordRune(c) {
			flags |= 0x20000 // RTL reading order
			break
		}
	}
	pDrawText.Call(dc, ptr(&u[0]), uintptr(len(u)), ptr(&r), flags)
	pSelectObject.Call(dc, old)
}

// paint runs draw on an off-screen bitmap to avoid flicker.
func paint(hwnd uintptr, bg uint32, draw func(dc uintptr, w, h int)) {
	var ps paintStruct
	hdc, _, _ := pBeginPaint.Call(hwnd, ptr(&ps))
	var rc rect
	pGetClientRect.Call(hwnd, ptr(&rc))
	mem, _, _ := pCreateCompatDC.Call(hdc)
	bmp, _, _ := pCreateCompatBmp.Call(hdc, uintptr(rc.R), uintptr(rc.B))
	old, _, _ := pSelectObject.Call(mem, bmp)
	br, _, _ := pCreateSolidBrush.Call(colorref(bg))
	pFillRect.Call(mem, ptr(&rc), br)
	pDeleteObject.Call(br)
	draw(mem, int(rc.R), int(rc.B))
	pBitBlt.Call(hdc, 0, 0, uintptr(rc.R), uintptr(rc.B), mem, 0, 0, 0x00CC0020)
	pSelectObject.Call(mem, old)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	pEndPaint.Call(hwnd, ptr(&ps))
}

func rc(l, t, r, b int) rect { return rect{int32(l), int32(t), int32(r), int32(b)} }
