// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

func regDword(key, name string, fallback uint32) uint32 {
	var v, size uint32 = 0, 4
	r, _, _ := pRegGetValue.Call(hkcu, ptr(u16(key)), ptr(u16(name)), 0x10 /*RRF_RT_REG_DWORD*/, 0, ptr(&v), ptr(&size))
	if r != 0 {
		return fallback
	}
	return v
}

func currentTheme(i int) Theme {
	if i != 0 {
		return themes[i]
	}
	light := regDword(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme", 1) != 0
	a := regDword(`Software\Microsoft\Windows\DWM`, "AccentColor", 0xFFD77800) // 0xAABBGGRR
	return windowsTheme(light, (a&0xFF)<<16|a&0xFF00|a>>16&0xFF)
}
