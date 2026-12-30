// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var exeDir, dataDir string

// initPaths keeps user files next to the program, or in AppData if that folder is read-only.
// Files saved by earlier versions in AppData are copied over once.
func initPaths() {
	exeDir = "."
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	old := exeDir
	if base, err := os.UserConfigDir(); err == nil {
		old = filepath.Join(base, "MK-Type-Auto")
	}
	dataDir = exeDir
	if !writable(dataDir) {
		dataDir = old
		_ = os.MkdirAll(dataDir, 0o700)
	}
	configPath = filepath.Join(dataDir, "MK-Type-Auto.json")
	userPath = filepath.Join(dataDir, "learned.json")
	migrate := map[string]string{"config.json": configPath, "learned.json": userPath,
		"mywords.txt": filepath.Join(dataDir, "mywords.txt")}
	for name, dst := range migrate {
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(old, name)); err == nil {
			_ = os.WriteFile(dst, b, 0o600)
		}
	}
}

type browseInfo struct {
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Param    uintptr
	Image              int32
}

// pickFolder shows the Windows folder chooser.
func pickFolder(owner uintptr, title string) (string, bool) {
	var name, path [1024]uint16
	bi := browseInfo{Owner: owner, DisplayName: &name[0], Title: u16(title), Flags: 0x1 | 0x40}
	pidl, _, _ := shell32.NewProc("SHBrowseForFolderW").Call(ptr(&bi))
	if pidl == 0 {
		return "", false
	}
	defer ole32.NewProc("CoTaskMemFree").Call(pidl)
	ok, _, _ := shell32.NewProc("SHGetPathFromIDListW").Call(pidl, ptr(&path[0]))
	return syscall.UTF16ToString(path[:]), ok != 0
}

func chooseModelsDir() {
	dir, ok := pickFolder(settingsWnd, "پوشه مدل‌های گفتار را انتخاب کنید")
	if !ok || downloading.Load() || voice.state != voiceIdle {
		return
	}
	// A folder inside the program folder is stored as a relative path, so it moves with it.
	if rel, err := filepath.Rel(exeDir, dir); err == nil && !strings.HasPrefix(rel, "..") {
		dir = rel
	}
	cfg.ModelsDir = dir
	stopRecognizer()
}

func nextModel() {
	if downloading.Load() || voice.state != voiceIdle {
		return
	}
	cfg.Model = cfg.Models[(cfg.modelIndex()+1)%len(cfg.Models)].ID
	stopRecognizer()
}
