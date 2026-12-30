// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func load(t testing.TB) *Engine {
	f, err := os.Open("assets/words.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	e := NewEngine()
	e.Load(f, 1)
	return e
}

func TestSuggest(t *testing.T) {
	e := load(t)
	for _, p := range []string{"سل", "میر", "کتاب", "ا", "خوا"} {
		got := e.Suggest(p, "", 6)
		if len(got) == 0 {
			t.Fatalf("no suggestions for %q", p)
		}
		t.Log(p, "→", got)
	}
	if e.Suggest("ققققق", "", 5) != nil && len(e.Suggest("ققققق", "", 5)) != 0 {
		t.Fatal("unexpected")
	}
}

func TestLearn(t *testing.T) {
	e := load(t)
	if e.Learn("abc123", "") != "" || len(e.User.Words) != 0 {
		t.Fatal("unknown text must not be stored")
	}
	for range 30 {
		e.Learn("سلامتی", "")
	}
	if got := e.Suggest("سلا", "", 3); got[0] != "سلامتی" {
		t.Fatal(got)
	}
}

func TestEdit(t *testing.T) {
	if n, s := edit("سلا", "سلام", true); n != 0 || s != "م " {
		t.Fatal(n, s)
	}
	if n, s := edit("میر", "می‌رم", false); n != 3 || s != "می‌رم" {
		t.Fatal(n, s)
	}
}

func BenchmarkOneLetter(b *testing.B) {
	e := load(b)
	for b.Loop() {
		e.Suggest("م", "", 6)
	}
}

func TestLiveText(t *testing.T) {
	var l liveText
	screen := []rune{}
	feed := func(line string) {
		ev, err := parseEvents(line)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ev {
			l.apply(e)
		}
	}
	put := func(back int, text string) { screen = append(screen[:len(screen)-back], []rune(text)...) }
	check := func(want string) {
		t.Helper()
		if string(screen) != want {
			t.Fatalf("got %q want %q", string(screen), want)
		}
	}
	feed(`[{"type":"partial","open":[{"text":"سلام"},{"text":"شم..."}]}]`)
	put(l.render(true))
	check("سلام شم")
	feed(`[{"type":"partial","open":[{"text":"سلام"},{"text":"شما"},{"text":"خوبید"}]}]`)
	put(l.render(true))
	check("سلام شما خوبید")
	feed(`[{"type":"commit","words":[{"text":"سلام"},{"text":"شما"}]}]`)
	put(l.render(true))
	check("سلام شما خوبید")
	// The user clicks elsewhere: the word on screen must not be typed twice.
	l.interrupt()
	feed(`[{"type":"commit","words":[{"text":"خوبی"}]},{"type":"partial","open":[{"text":"من"}]}]`)
	screen = screen[:0]
	put(l.render(true))
	check("من")
	put(l.finish())
	check("من ")
}

func TestConfig(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/c.json"
	c := loadConfig(path)
	c.Theme, c.Model, c.ModelsDir = 3, "mine", "speech"
	c.Models = append(c.Models, ModelSpec{ID: "mine", Type: "tinyasr", Language: "fa",
		Model: ModelFile{Name: "x.tzf"}, VAD: ModelFile{Name: "v.onnx"}},
		ModelSpec{ID: "bad", Type: "tinyasr", Model: ModelFile{Name: "../x"}, VAD: ModelFile{Name: "v"}})
	c.save(path)
	got := loadConfig(path)
	if got.Theme != 3 || got.selectedModel().ID != "mine" || len(got.Models) != 3 {
		t.Fatalf("%+v", got)
	}
	if got.modelsPath(dir) != filepath.Join(dir, "speech") {
		t.Fatal(got.modelsPath(dir))
	}
	os.WriteFile(path, []byte("{broken"), 0o600)
	if loadConfig(path).Model != "fa" {
		t.Fatal("default expected")
	}
	if _, err := os.Stat(path + ".bad"); err != nil {
		t.Fatal("broken settings must be kept")
	}
}
