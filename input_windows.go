// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"unicode/utf16"
	"unsafe"
)

const ownInput = 0x4D4B5441 // marks our own SendInput events

var (
	typed, prevWord string
	lastFg          uintptr
	lastClick       point
	swallowed       = map[uint32]bool{}
)

func down(vk uintptr) bool {
	r, _, _ := pGetAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}

func resetWord() {
	typed, prevWord = "", ""
	pKillTimer.Call(popup.hwnd, 1)
	if voice.state == voiceIdle {
		hidePopup()
	}
}

// refresh recomputes the list; drawing is delayed so the app can move its caret first.
func refresh() {
	var items []string
	if typed != "" {
		items = engine.Suggest(typed, prevWord, cfg.Count)
	} else if cfg.NextWord && prevWord != "" {
		items = engine.NextWords(prevWord, cfg.Count)
	}
	popup.items, popup.sel = items, 0
	if len(items) == 0 {
		hidePopup()
		return
	}
	pSetTimer.Call(popup.hwnd, 1, 35, 0)
}

func finishWord() {
	if typed != "" && cfg.Learn {
		prevWord = engine.Learn(typed, prevWord)
	} else {
		prevWord = ""
	}
	typed = ""
}

// accept queues the replacement so that the keyboard hook returns at once.
func accept(i int) {
	if i >= 0 && i < len(popup.items) {
		pPostMessage.Call(mainWnd, wmApp+2, uintptr(i), 0)
	}
}

func doAccept(i int) {
	if i < 0 || i >= len(popup.items) {
		return
	}
	word := popup.items[i]
	back, s := edit(typed, word, cfg.Space)
	var in []keyInput
	add := func(vk, scan uint16, flags uint32) {
		in = append(in, keyInput{Type: 1, Vk: vk, Scan: scan, Flags: flags, Extra: ownInput})
	}
	for _, vk := range []uint16{0xA2, 0xA3, 0xA0, 0xA1} { // release Ctrl and Shift
		if down(uintptr(vk)) {
			add(vk, 0, 2)
		}
	}
	for range back {
		add(0x08, 0, 0)
		add(0x08, 0, 2)
	}
	for _, u := range utf16.Encode([]rune(s)) {
		add(0, u, 4)   // KEYEVENTF_UNICODE
		add(0, u, 4|2) // key up
	}
	hidePopup()
	if len(in) > 0 {
		pSendInput.Call(uintptr(len(in)), ptr(&in[0]), unsafe.Sizeof(in[0]))
	}
	if cfg.Learn {
		engine.Learn(word, prevWord)
	}
	if cfg.Space {
		typed, prevWord = "", word
		if cfg.NextWord {
			refresh()
		}
	} else {
		typed = word
	}
}

// chars translates a key press using the layout of the focused application.
func chars(k *kbdHook, fg uintptr) []rune {
	if k.Vk == 0xE7 { // VK_PACKET: on-screen and other virtual keyboards
		return []rune{rune(k.Scan)}
	}
	var state [256]byte
	for _, vk := range []uintptr{0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA5} {
		if down(vk) {
			state[vk] = 0x80
		}
	}
	if caps, _, _ := pGetKeyState.Call(0x14); caps&1 != 0 {
		state[0x14] = 1
	}
	target := fg
	if gi, ok := focusInfo(fg); ok && gi.Focus != 0 {
		target = gi.Focus
	}
	tid, _, _ := pGetWindowThread.Call(target, 0)
	layout, _, _ := pGetKeyboardLayout.Call(tid)
	var buf [8]uint16
	// flag 4: do not change the keyboard state (keeps dead keys intact)
	n, _, _ := pToUnicodeEx.Call(uintptr(k.Vk), uintptr(k.Scan), ptr(&state[0]), ptr(&buf[0]), 8, 4, layout)
	if int32(n) <= 0 {
		return nil
	}
	return utf16.Decode(buf[:int32(n)])
}

// handleKey returns true when the key must not reach the application.
func handleKey(k *kbdHook) bool {
	fg, _, _ := pGetForeground.Call()
	if fg != lastFg {
		lastFg = fg
		resetWord()
	}
	if fg == 0 || fg == settingsWnd {
		return false
	}
	vk := k.Vk
	ctrl, alt, win := down(0x11), down(0x12), down(0x5B) || down(0x5C)

	if popup.visible {
		switch {
		case vk == acceptKeys[cfg.Accept].Key && !alt && !win && (!ctrl || vk == 0xA3):
			accept(popup.sel)
			return true
		case (vk == 0x26 || vk == 0x28) && !ctrl && !alt && !win: // up, down
			d := 1
			if vk == 0x26 {
				d = len(popup.items) - 1
			}
			popup.sel = (popup.sel + d) % len(popup.items)
			pInvalidateRect.Call(popup.hwnd, 0, 0)
			return true
		case vk == 0x1B: // Esc
			resetWord()
			return true
		case ctrl && !alt && vk >= '1' && vk <= '9' && int(vk-'1') < len(popup.items):
			accept(int(vk - '1'))
			return true
		}
	}
	switch vk {
	case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x14, 0x5B, 0x5C:
		return false // modifiers alone change nothing
	}
	// Ctrl+Alt together is AltGr and may produce characters.
	if win || (ctrl != alt && !(ctrl && down(0xA5))) {
		resetWord()
		return false
	}
	if vk == 0x08 { // backspace
		if r := []rune(typed); len(r) > 0 {
			typed = string(r[:len(r)-1])
			refresh()
		} else {
			resetWord()
		}
		return false
	}
	// arrows, Home, End, Delete, Enter, Tab, ...
	if (vk >= 0x21 && vk <= 0x2E) || vk == 0x0D || vk == 0x09 || vk == 0x1B {
		if vk == 0x0D || vk == 0x09 {
			finishWord()
		}
		resetWord()
		return false
	}
	cs := chars(k, fg)
	if len(cs) == 0 {
		return false
	}
	if isPasswordField(fg) {
		resetWord()
		return false
	}
	for _, c := range cs {
		switch {
		case isWordRune(c):
			typed += string(c)
			if len([]rune(typed)) > 40 {
				typed = ""
			}
		case c == ' ':
			finishWord()
		default:
			typed, prevWord = "", ""
		}
	}
	refresh()
	return false
}

// userKey reports whether a key press can change text or move the cursor.
func userKey(vk uint32) bool {
	switch vk {
	case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5, 0x14, 0x5B, 0x5C, 0x1B:
		return false
	}
	return vk != hotKeysVoice[cfg.VoiceKey].Key && !down(0x11) && !down(0x12)
}

func keyboardProc(code, wp, lp uintptr) uintptr {
	if int32(code) == 0 && (enabled || voice.state != voiceIdle) {
		k := *(**kbdHook)(unsafe.Pointer(&lp))
		if k.Extra != ownInput {
			if voice.state != voiceIdle {
				// Suggestions pause during dictation; Esc ends it. Any other key the user
				// types means the provisional words must no longer be rewritten.
				if (wp == wmKeyDown || wp == wmSysKeyDown) && userKey(k.Vk) {
					voice.live.interrupt()
				}
				if k.Vk == 0x1B && voice.state == voiceRecording && (wp == wmKeyDown || wp == wmSysKeyDown) {
					pPostMessage.Call(mainWnd, wmApp+4, 0, 0)
					swallowed[k.Vk] = true
					return 1
				}
			} else if wp == wmKeyDown || wp == wmSysKeyDown {
				if handleKey(k) {
					swallowed[k.Vk] = true
					return 1
				}
				delete(swallowed, k.Vk)
			}
			if wp != wmKeyDown && wp != wmSysKeyDown && swallowed[k.Vk] {
				delete(swallowed, k.Vk)
				return 1
			}
		}
	}
	r, _, _ := pCallNextHook.Call(0, code, wp, lp)
	return r
}

func mouseProc(code, wp, lp uintptr) uintptr {
	if int32(code) == 0 && (wp == wmLButtonDown || wp == wmRButtonDown || wp == wmMButtonDown) {
		m := *(**mouseHook)(unsafe.Pointer(&lp))
		var r rect
		pGetWindowRect.Call(popup.hwnd, ptr(&r))
		inside := popup.visible && m.Pt.X >= r.L && m.Pt.X < r.R && m.Pt.Y >= r.T && m.Pt.Y < r.B
		if !inside {
			lastClick = m.Pt
			if voice.state != voiceIdle {
				voice.live.interrupt()
			}
			resetWord()
		}
	}
	r, _, _ := pCallNextHook.Call(0, code, wp, lp)
	return r
}
