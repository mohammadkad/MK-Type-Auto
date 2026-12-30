// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	oleacc   = syscall.NewLazyDLL("oleacc.dll")

	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pPostMessage       = user32.NewProc("PostMessageW")
	pShowWindow        = user32.NewProc("ShowWindow")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pDestroyWindow     = user32.NewProc("DestroyWindow")
	pInvalidateRect    = user32.NewProc("InvalidateRect")
	pBeginPaint        = user32.NewProc("BeginPaint")
	pEndPaint          = user32.NewProc("EndPaint")
	pGetClientRect     = user32.NewProc("GetClientRect")
	pGetWindowRect     = user32.NewProc("GetWindowRect")
	pSetWindowRgn      = user32.NewProc("SetWindowRgn")
	pSetTimer          = user32.NewProc("SetTimer")
	pKillTimer         = user32.NewProc("KillTimer")
	pSetHook           = user32.NewProc("SetWindowsHookExW")
	pUnhook            = user32.NewProc("UnhookWindowsHookEx")
	pCallNextHook      = user32.NewProc("CallNextHookEx")
	pSendInput         = user32.NewProc("SendInput")
	pToUnicodeEx       = user32.NewProc("ToUnicodeEx")
	pGetKeyboardLayout = user32.NewProc("GetKeyboardLayout")
	pGetAsyncKeyState  = user32.NewProc("GetAsyncKeyState")
	pGetKeyState       = user32.NewProc("GetKeyState")
	pGetForeground     = user32.NewProc("GetForegroundWindow")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pGetWindowThread   = user32.NewProc("GetWindowThreadProcessId")
	pGetGUIThreadInfo  = user32.NewProc("GetGUIThreadInfo")
	pClientToScreen    = user32.NewProc("ClientToScreen")
	pGetWindowLong     = user32.NewProc("GetWindowLongW")
	pGetClassName      = user32.NewProc("GetClassNameW")
	pMonitorFromPoint  = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pRegisterHotKey    = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey  = user32.NewProc("UnregisterHotKey")
	pCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	pAppendMenu        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	pDestroyMenu       = user32.NewProc("DestroyMenu")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pDrawText          = user32.NewProc("DrawTextW")
	pFillRect          = user32.NewProc("FillRect")
	pCreateIcon        = user32.NewProc("CreateIconIndirect")
	pGetDC             = user32.NewProc("GetDC")
	pReleaseDC         = user32.NewProc("ReleaseDC")
	pSetDpiContext     = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForSystem   = user32.NewProc("GetDpiForSystem")
	pAdjustWindowRect  = user32.NewProc("AdjustWindowRect")
	pLoadCursor        = user32.NewProc("LoadCursorW")
	pMessageBox        = user32.NewProc("MessageBoxW")

	pCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
	pCreatePen         = gdi32.NewProc("CreatePen")
	pSelectObject      = gdi32.NewProc("SelectObject")
	pDeleteObject      = gdi32.NewProc("DeleteObject")
	pDeleteDC          = gdi32.NewProc("DeleteDC")
	pRoundRect         = gdi32.NewProc("RoundRect")
	pCreateRoundRgn    = gdi32.NewProc("CreateRoundRectRgn")
	pCreateFont        = gdi32.NewProc("CreateFontW")
	pSetTextColor      = gdi32.NewProc("SetTextColor")
	pSetBkMode         = gdi32.NewProc("SetBkMode")
	pCreateCompatDC    = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatBmp   = gdi32.NewProc("CreateCompatibleBitmap")
	pCreateBitmap      = gdi32.NewProc("CreateBitmap")
	pBitBlt            = gdi32.NewProc("BitBlt")
	pAddFontMem        = gdi32.NewProc("AddFontMemResourceEx")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pCreateMutex       = kernel32.NewProc("CreateMutexW")
	pNotifyIcon        = shell32.NewProc("Shell_NotifyIconW")
	pRegSetKeyValue    = advapi32.NewProc("RegSetKeyValueW")
	pRegDeleteKeyValue = advapi32.NewProc("RegDeleteKeyValueW")
	pRegGetValue       = advapi32.NewProc("RegGetValueW")
	pCoInitialize      = ole32.NewProc("CoInitialize")
	pAccFromWindow     = oleacc.NewProc("AccessibleObjectFromWindow")
)

const (
	wmDestroy, wmPaint, wmClose, wmEraseBkgnd  = 0x2, 0xF, 0x10, 0x14
	wmMouseActivate, wmTimer                   = 0x21, 0x113
	wmLButtonDown, wmLButtonUp, wmRButtonDown  = 0x201, 0x202, 0x204
	wmRButtonUp, wmMButtonDown, wmMouseWheel   = 0x205, 0x207, 0x20A
	wmKeyDown, wmKeyUp, wmSysKeyDown, wmHotKey = 0x100, 0x101, 0x104, 0x312
	wmApp                                      = 0x8000
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }

type wndClassEx struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSm                             uintptr
}

type msgT struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
}

type paintStruct struct {
	Hdc                uintptr
	Erase              int32
	Paint              rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}

type kbdHook struct {
	Vk, Scan, Flags, Time uint32
	Extra                 uintptr
}

type mouseHook struct {
	Pt                point
	Data, Flags, Time uint32
	Extra             uintptr
}

type keyInput struct {
	Type     uint32
	_        uint32
	Vk, Scan uint16
	Flags    uint32
	Time     uint32
	Extra    uintptr
	_        [8]byte
}

type guiThreadInfo struct {
	Size, Flags                                        uint32
	Active, Focus, Capture, MenuOwner, MoveSize, Caret uintptr
	RcCaret                                            rect
}

type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

type notifyIconData struct {
	Size                       uint32
	Hwnd                       uintptr
	ID, Flags, CallbackMessage uint32
	Icon                       uintptr
	Tip                        [128]uint16
	State, StateMask           uint32
	Info                       [256]uint16
	Version                    uint32
	InfoTitle                  [64]uint16
	InfoFlags                  uint32
	GuidItem                   [16]byte
	BalloonIcon                uintptr
}

type iconInfo struct {
	FIcon       int32
	X, Y        uint32
	Mask, Color uintptr
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func ptr[T any](v *T) uintptr { return uintptr(unsafe.Pointer(v)) }

// colorref converts 0xRRGGBB to the GDI 0x00BBGGRR order.
func colorref(c uint32) uintptr {
	return uintptr(c>>16&0xFF | c&0xFF00 | (c&0xFF)<<16)
}
