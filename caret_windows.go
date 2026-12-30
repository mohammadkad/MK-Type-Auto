// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"syscall"
	"unsafe"
)

var iidAccessible = syscall.GUID{Data1: 0x618736e0, Data2: 0x3c3d, Data3: 0x11cf,
	Data4: [8]byte{0x81, 0x0c, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}}

type variant struct {
	VT         uint16
	_, _, _    uint16
	Val1, Val2 uintptr
}

func focusInfo(fg uintptr) (guiThreadInfo, bool) {
	tid, _, _ := pGetWindowThread.Call(fg, 0)
	gi := guiThreadInfo{}
	gi.Size = uint32(unsafe.Sizeof(gi))
	ok, _, _ := pGetGUIThreadInfo.Call(tid, ptr(&gi))
	return gi, ok != 0
}

// isPasswordField detects classic Win32 password boxes.
func isPasswordField(fg uintptr) bool {
	gi, ok := focusInfo(fg)
	if !ok || gi.Focus == 0 {
		return false
	}
	var cls [64]uint16
	pGetClassName.Call(gi.Focus, ptr(&cls[0]), 64)
	style, _, _ := pGetWindowLong.Call(gi.Focus, ^uintptr(15)) // GWL_STYLE = -16
	name := syscall.UTF16ToString(cls[:])
	return (name == "Edit" || name == "EDIT") && style&0x20 != 0
}

// caretRect finds the text cursor in screen coordinates.
func caretRect(fg uintptr) (rect, bool) {
	gi, ok := focusInfo(fg)
	// 1) classic system caret (Notepad, Win32 apps, Office and many others)
	if ok && gi.Caret != 0 && gi.RcCaret.B > gi.RcCaret.T {
		a := point{gi.RcCaret.L, gi.RcCaret.T}
		b := point{gi.RcCaret.R, gi.RcCaret.B}
		pClientToScreen.Call(gi.Caret, ptr(&a))
		pClientToScreen.Call(gi.Caret, ptr(&b))
		return rect{a.X, a.Y, b.X, b.Y}, true
	}
	// 2) accessibility caret (Chrome, Edge, Firefox, VS Code, ...)
	target := fg
	if ok && gi.Focus != 0 {
		target = gi.Focus
	}
	var acc uintptr
	hr, _, _ := pAccFromWindow.Call(target, uintptr(0xFFFFFFF8) /*OBJID_CARET*/, ptr(&iidAccessible), ptr(&acc))
	if int32(hr) < 0 || acc == 0 {
		return rect{}, false
	}
	vtbl := *(**[28]uintptr)(unsafe.Pointer(acc))
	defer syscall.SyscallN(vtbl[2], acc) // Release
	var x, y, w, h int32
	self := variant{VT: 3 /*VT_I4, CHILDID_SELF*/}
	// accLocation; a VARIANT argument is passed by reference in the Windows x64 ABI.
	hr, _, _ = syscall.SyscallN(vtbl[22], acc, ptr(&x), ptr(&y), ptr(&w), ptr(&h), ptr(&self))
	if int32(hr) != 0 || h <= 0 || (x == 0 && y == 0) {
		return rect{}, false
	}
	return rect{x, y, x + w, y + h}, true
}
