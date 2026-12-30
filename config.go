// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"os"
)

type Theme struct {
	Name                                  string
	Bg, Fg, Dim, Accent, AccentFg, Border uint32 // 0xRRGGBB
}

// Index 0 follows Windows; its colours are filled in at run time.
var themes = []Theme{
	{Name: "ویندوز"},
	{"شب", 0x1E1F26, 0xE8E9EF, 0x8B8E9C, 0x6C7BFF, 0xFFFFFF, 0x343643},
	{"روز", 0xFFFFFF, 0x23252D, 0x8A8F9C, 0x2F6FED, 0xFFFFFF, 0xD9DCE3},
	{"فیروزه", 0x0F2A2E, 0xE4F6F5, 0x7FA9AA, 0x14B8A6, 0x04211E, 0x1F4A4F},
	{"انار", 0x2A1418, 0xFBECEE, 0xB58A91, 0xE5484D, 0xFFFFFF, 0x4A252C},
	{"کویر", 0xF6EFE2, 0x43341F, 0x9B8766, 0xC2772E, 0xFFFFFF, 0xE0D2B8},
	{"بنفشه", 0x221A33, 0xEFEAFB, 0x9D92BD, 0xA66CFF, 0xFFFFFF, 0x3B2F57},
}

type keyChoice struct {
	Name     string
	Mod, Key uint32
}

var acceptKeys = []keyChoice{{"Tab", 0, 0x09}, {"Enter", 0, 0x0D}, {"Ctrl راست", 0, 0xA3}, {"F2", 0, 0x71}}

// Mod values are the RegisterHotKey flags: ALT=1, CTRL=2, SHIFT=4.
var hotKeys = []keyChoice{
	{"Ctrl+Alt+Space", 3, 0x20},
	{"Ctrl+Shift+F12", 6, 0x7B},
	{"Alt+F10", 1, 0x79},
	{"Ctrl+Alt+M", 3, 0x4D},
}

// windowsTheme builds the default theme from the system mode and accent colour.
func windowsTheme(light bool, accent uint32) Theme {
	t := Theme{Name: "ویندوز", Bg: 0x2C2C2C, Fg: 0xFFFFFF, Dim: 0xA6A6A6, Border: 0x454545, Accent: accent}
	if light {
		t.Bg, t.Fg, t.Dim, t.Border = 0xF9F9F9, 0x1A1A1A, 0x6B6B6B, 0xDADADA
	}
	t.AccentFg = 0xFFFFFF
	if (accent>>16&0xFF)*299+(accent>>8&0xFF)*587+(accent&0xFF)*114 > 150000 {
		t.AccentFg = 0x000000
	}
	return t
}

var hotKeysVoice = []keyChoice{
	{"Ctrl+Alt+V", 3, 0x56},
	{"Ctrl+Shift+Space", 6, 0x20},
	{"Alt+F9", 1, 0x78},
	{"F9", 0, 0x78},
}

type Config struct {
	Theme    int  `json:"theme"`
	Size     int  `json:"size"` // percent
	Count    int  `json:"count"`
	Accept   int  `json:"accept"`
	HotKey   int  `json:"hotkey"`
	VoiceKey int  `json:"voiceKey"`
	Space    bool `json:"space"`
	Learn    bool `json:"learn"`
	NextWord bool `json:"nextWord"`
	Instant  bool `json:"instantSpeech"` // type speech at once and correct it

	Model     string      `json:"model"`     // id of the selected speech model
	ModelsDir string      `json:"modelsDir"` // relative to the program folder, or absolute
	Models    []ModelSpec `json:"models"`
}

func defaultConfig() Config {
	c := Config{Size: 100, Count: 6, Space: true, Learn: true, Instant: true}
	c.fixModels()
	return c
}

func clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }

func (c *Config) fix() {
	c.Theme = clamp(c.Theme, 0, len(themes)-1)
	c.Size = clamp(c.Size, 70, 200)
	c.Count = clamp(c.Count, 3, 9)
	c.Accept = clamp(c.Accept, 0, len(acceptKeys)-1)
	c.HotKey = clamp(c.HotKey, 0, len(hotKeys)-1)
	c.VoiceKey = clamp(c.VoiceKey, 0, len(hotKeysVoice)-1)
	c.fixModels()
}

func loadConfig(path string) Config {
	c := defaultConfig()
	if b, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(b, &c) != nil {
			// Keep the unreadable file so hand edits are not lost.
			_ = os.WriteFile(path+".bad", b, 0o600)
			c = defaultConfig()
		}
	}
	c.fix()
	return c
}

func (c Config) save(path string) {
	if b, err := json.MarshalIndent(c, "", "  "); err == nil {
		_ = os.WriteFile(path, b, 0o600)
	}
}
