// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"encoding/json"
	"strings"
)

// speechEvent is one update from the recognizer: final ("commit") or provisional ("partial") words.
type speechEvent struct {
	Type  string
	Words []struct{ Text string }
	Open  []struct{ Text string }
}

func parseEvents(line string) ([]speechEvent, error) {
	var ev []speechEvent
	err := json.Unmarshal([]byte(line), &ev)
	return ev, err
}

func cleanWords(in []struct{ Text string }) (out []string) {
	for _, w := range in {
		// A trailing ellipsis only marks a pause in mid sentence.
		out = append(out, strings.Fields(strings.TrimRight(w.Text, ".…"))...)
	}
	return
}

// liveText tracks what dictation has typed, so provisional words can be corrected in place.
type liveText struct {
	final []string // final words not typed yet
	open  []string // latest provisional words
	shown string   // provisional text now on screen
	skip  int      // provisional words the user took over; never type them again
}

func (l *liveText) apply(e speechEvent) {
	switch e.Type {
	case "commit":
		w := cleanWords(e.Words)
		l.open = l.open[min(len(w), len(l.open)):]
		drop := min(l.skip, len(w))
		l.skip -= drop
		l.final = append(l.final, w[drop:]...)
	case "partial":
		l.open = cleanWords(e.Open)
	}
}

// render returns the edit that brings the screen up to date: backspaces, then text.
// With instant false only final words are typed.
func (l *liveText) render(instant bool) (backspaces int, text string) {
	target := ""
	if len(l.final) > 0 {
		target = strings.Join(l.final, " ") + " "
		l.final = nil
	}
	tail := ""
	if instant {
		tail = strings.Join(l.open[min(l.skip, len(l.open)):], " ")
	}
	target += tail
	old, new := []rune(l.shown), []rune(target)
	p := 0
	for p < len(old) && p < len(new) && old[p] == new[p] {
		p++
	}
	l.shown = tail
	return len(old) - p, string(new[p:])
}

// interrupt leaves the text on screen as it is, because the user typed or moved the cursor.
func (l *liveText) interrupt() {
	l.skip += len(strings.Fields(l.shown))
	l.shown = ""
}

// finish makes everything that is left final.
func (l *liveText) finish() (int, string) {
	l.final = append(l.final, l.open[min(l.skip, len(l.open)):]...)
	l.open, l.skip = nil, 0
	return l.render(false)
}
