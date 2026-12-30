// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

// MK-Type-Auto: the platform independent suggestion engine.
package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

const zwnj = '\u200c'

// foldKey makes matching tolerant to half-spaces, Arabic letter forms and alef variants.
func foldKey(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == zwnj || r == 'ـ' || (r >= 0x064B && r <= 0x065F):
			return -1
		case r == 'ي' || r == 'ى':
			return 'ی'
		case r == 'ك':
			return 'ک'
		case r == 'آ' || r == 'أ' || r == 'إ':
			return 'ا'
		}
		return r
	}, s)
}

// isWordRune reports whether r is part of a Persian word.
func isWordRune(r rune) bool {
	switch {
	case r == zwnj || r == 'ـ':
		return true
	case r >= 0x0621 && r <= 0x065F:
		return true
	case r == 'پ' || r == 'چ' || r == 'ژ' || r == 'گ' || r == 'ک' || r == 'ی' || r == 'ۀ':
		return true
	}
	return false
}

type entry struct {
	key, word string
	freq      int
}

// UserData is what the program learns. Only dictionary and custom words are stored.
type UserData struct {
	Words map[string]int            `json:"words"`
	Next  map[string]map[string]int `json:"next"`
}

type Engine struct {
	entries []entry
	known   map[string]bool
	User    UserData
	Dirty   bool
}

func NewEngine() *Engine {
	e := &Engine{known: map[string]bool{}}
	e.ClearUser()
	e.Dirty = false
	return e
}

func (e *Engine) ClearUser() {
	e.User = UserData{Words: map[string]int{}, Next: map[string]map[string]int{}}
	e.Dirty = true
}

// Load reads "word<TAB>frequency" lines. A missing frequency counts as fallback.
func (e *Engine) Load(r io.Reader, fallback int) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if len(f) == 0 || e.known[f[0]] {
			continue
		}
		n := fallback
		if len(f) > 1 {
			if v, err := strconv.Atoi(f[1]); err == nil {
				n = v
			}
		}
		e.known[f[0]] = true
		e.entries = append(e.entries, entry{foldKey(f[0]), f[0], n})
	}
	sort.SliceStable(e.entries, func(i, j int) bool { return e.entries[i].key < e.entries[j].key })
}

// Suggest returns up to n completions of prefix, best first. prev is the previous word.
func (e *Engine) Suggest(prefix, prev string, n int) []string {
	key := foldKey(prefix)
	if key == "" || n <= 0 {
		return nil
	}
	type cand struct {
		word  string
		score int
	}
	var top []cand
	i := sort.Search(len(e.entries), func(i int) bool { return e.entries[i].key >= key })
	for ; i < len(e.entries) && strings.HasPrefix(e.entries[i].key, key); i++ {
		en := e.entries[i]
		if en.word == prefix {
			continue
		}
		s := en.freq + 2000*e.User.Words[en.word] + 8000*e.User.Next[prev][en.word]
		if len(top) == n && s <= top[n-1].score {
			continue
		}
		j := sort.Search(len(top), func(j int) bool { return top[j].score < s })
		top = append(top, cand{})
		copy(top[j+1:], top[j:])
		top[j] = cand{en.word, s}
		if len(top) > n {
			top = top[:n]
		}
	}
	out := make([]string, len(top))
	for i, c := range top {
		out[i] = c.word
	}
	return out
}

// NextWords predicts the word after prev from what the user has typed before.
func (e *Engine) NextWords(prev string, n int) []string {
	m := e.User.Next[prev]
	var out []string
	for w := range m {
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool {
		if m[out[i]] != m[out[j]] {
			return m[out[i]] > m[out[j]]
		}
		return out[i] < out[j]
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Learn counts a finished word and returns it, or "" for unknown text (never stored).
func (e *Engine) Learn(word, prev string) string {
	if !e.known[word] {
		return ""
	}
	e.User.Words[word]++
	if prev != "" {
		if e.User.Next[prev] == nil {
			e.User.Next[prev] = map[string]int{}
		}
		e.User.Next[prev][word]++
	}
	e.Dirty = true
	return word
}

func (e *Engine) LoadUser(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var u UserData
	if json.Unmarshal(b, &u) == nil {
		if u.Words != nil {
			e.User.Words = u.Words
		}
		if u.Next != nil {
			e.User.Next = u.Next
		}
	}
}

func (e *Engine) SaveUser(path string) {
	if !e.Dirty {
		return
	}
	if b, err := json.Marshal(e.User); err == nil && os.WriteFile(path, b, 0o600) == nil {
		e.Dirty = false
	}
}

// edit computes how to turn the typed text into word: backspaces, then text to type.
func edit(typed, word string, space bool) (backspaces int, text string) {
	if strings.HasPrefix(word, typed) {
		text = word[len(typed):]
	} else {
		backspaces, text = len([]rune(typed)), word
	}
	if space {
		text += " "
	}
	return
}
