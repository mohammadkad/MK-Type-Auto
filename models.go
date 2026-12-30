// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "path/filepath"

const modelBase = "https://raw.githubusercontent.com/dkaraush/tinyasr/8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0/models/"

// ModelFile is one file of a model. URL points to its gzip download.
type ModelFile struct {
	Name   string `json:"name"`
	URL    string `json:"url,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	Size   int64  `json:"size,omitempty"`
}

// ModelSpec describes a speech model. Users may add their own to the settings file.
type ModelSpec struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Type     string    `json:"type"` // only "tinyasr" is supported
	Language string    `json:"language"`
	Model    ModelFile `json:"model"`
	VAD      ModelFile `json:"vad"`
}

func (m ModelSpec) files() []ModelFile { return []ModelFile{m.Model, m.VAD} }

func (m ModelSpec) valid() bool {
	// File names must be plain names inside the models folder.
	plain := func(n string) bool { return n != "" && n != "." && n != ".." && filepath.Base(n) == n }
	return m.ID != "" && m.Type == "tinyasr" && plain(m.Model.Name) && plain(m.VAD.Name)
}

func defaultModels() []ModelSpec {
	vad := ModelFile{"silero_vad.onnx", modelBase + "silero_vad.onnx.gz", "4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13", 1936861}
	return []ModelSpec{
		{"fa", "TinyASR فارسی", "tinyasr", "fa",
			ModelFile{"fa.tzf", modelBase + "fa.tzf.gz", "aaec798b1752cac92070a21f76ade1eb5773d118990345006f92891978a81514", 35815700}, vad},
		{"en-fa", "TinyASR انگلیسی و فارسی", "tinyasr", "fa",
			ModelFile{"en-fa.tzf", modelBase + "en-fa.tzf.gz", "026ec5da9f9eede7619f2c18e1fe2766a389dd6368f998572d2edc7cb9e36411", 30111631}, vad},
	}
}

// fixModels drops unusable entries, restores the built-in ones and checks the selection.
func (c *Config) fixModels() {
	var list []ModelSpec
	seen := map[string]bool{}
	for _, m := range append(c.Models, defaultModels()...) {
		if m.valid() && !seen[m.ID] {
			seen[m.ID] = true
			list = append(list, m)
		}
	}
	c.Models = list
	if !seen[c.Model] {
		c.Model = "fa"
	}
	if c.ModelsDir == "" {
		c.ModelsDir = "models"
	}
}

func (c Config) modelIndex() int {
	for i, m := range c.Models {
		if m.ID == c.Model {
			return i
		}
	}
	return 0
}

func (c Config) selectedModel() ModelSpec { return c.Models[c.modelIndex()] }

// modelsPath resolves the models folder; relative paths start at the program folder.
func (c Config) modelsPath(exeDir string) string {
	if filepath.IsAbs(c.ModelsDir) {
		return filepath.Clean(c.ModelsDir)
	}
	return filepath.Join(exeDir, c.ModelsDir)
}
