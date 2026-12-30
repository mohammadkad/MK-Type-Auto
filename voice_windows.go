// MK-Type-Auto - Persian word completion and speech typing for Windows.
// Author: Mohammad Kadkhodaei (https://github.com/mohammadkad)
// SPDX-License-Identifier: GPL-3.0-or-later

// Live speech to text: the microphone is streamed to Telegram's TinyASR (offline) and typed as it is heard.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

//go:embed asr/mk-asr-avx2.exe.gz asr/mk-asr-base.exe.gz
var asrFiles embed.FS

var (
	winmm          = syscall.NewLazyDLL("winmm.dll")
	pWaveOpen      = winmm.NewProc("waveInOpen")
	pWavePrepare   = winmm.NewProc("waveInPrepareHeader")
	pWaveUnprepare = winmm.NewProc("waveInUnprepareHeader")
	pWaveAdd       = winmm.NewProc("waveInAddBuffer")
	pWaveStart     = winmm.NewProc("waveInStart")
	pWaveReset     = winmm.NewProc("waveInReset")
	pWaveClose     = winmm.NewProc("waveInClose")
	pCPUFeature    = kernel32.NewProc("IsProcessorFeaturePresent")
)

type waveFormat struct {
	Tag, Channels      uint16
	Rate, BytesPerSec  uint32
	Align, Bits, Extra uint16
}

type waveHdr struct {
	Data             uintptr
	Length, Recorded uint32
	User             uintptr
	Flags, Loops     uint32
	Next, Reserved   uintptr
}

const (
	sampleRate = 16000
	chunkBytes = sampleRate / 5 // 100 ms of 16-bit audio
	whdrDone   = 1
)

const (
	voiceIdle = iota
	voiceRecording
	voiceBusy // stopped, waiting for the last words
)

// voiceMsg travels from the recognizer goroutines to the window thread.
type voiceMsg struct {
	events []speechEvent
	done   bool
	err    error
}

var voice struct {
	state   int
	handle  uintptr
	headers [30]*waveHdr // 3 s of audio may wait while the window thread is busy
	buffers [30][]byte
	next    int
	level   int
	ticks   int
	audio   chan []byte
	out     chan voiceMsg
	live    liveText
	window  uintptr // where the provisional text was typed
}

// The recognizer process stays alive between recordings so the model loads once.
var asrProc struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

// unpack writes an embedded helper program into dir, reusing a matching copy.
func unpack(dir, name string) (string, error) {
	data, err := asrFiles.ReadFile("asr/" + name + ".gz")
	if err != nil {
		return "", err
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, raw) {
		return path, nil
	}
	return path, os.WriteFile(path, raw, 0o755)
}

func startRecognizer() error {
	if asrProc.cmd != nil {
		return nil
	}
	dir, ok := findModel()
	if !ok {
		return errors.New("مدل گفتار پیدا نشد")
	}
	helper := "mk-asr-base.exe"
	if r, _, _ := pCPUFeature.Call(40 /*AVX2*/); r != 0 {
		helper = "mk-asr-avx2.exe"
	}
	spec := cfg.selectedModel()
	path, err := unpack(dir, helper)
	if err != nil {
		return err
	}
	// Relative names: the helper's C runtime cannot open non-ANSI (Persian) user paths.
	cmd := exec.Command(path, spec.Model.Name, spec.VAD.Name, spec.Language)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	asrProc.cmd, asrProc.in, asrProc.out = cmd, in, bufio.NewReader(out)
	return nil
}

func stopRecognizer() {
	if asrProc.cmd != nil {
		asrProc.in.Close()
		_ = asrProc.cmd.Process.Kill()
		_ = asrProc.cmd.Wait()
		asrProc.cmd = nil
	}
}

// recognize feeds one dictation to the helper and reports what it hears.
func recognize(audio <-chan []byte, out chan<- voiceMsg) {
	fail := func(err error) {
		out <- voiceMsg{err: err}
		for range audio {
		}
	}
	if err := startRecognizer(); err != nil {
		fail(err)
		return
	}
	in, lines := asrProc.in, asrProc.out
	go func() {
		for {
			line, err := lines.ReadString('\n')
			line = strings.TrimSpace(line)
			switch {
			case err != nil:
				out <- voiceMsg{err: errors.New("موتور گفتار متوقف شد")}
				return
			case line == "END":
				out <- voiceMsg{done: true}
				return
			case strings.HasPrefix(line, "ERR "):
				out <- voiceMsg{err: errors.New(line[4:])}
				return
			}
			if ev, err := parseEvents(line); err == nil {
				out <- voiceMsg{events: ev}
			}
		}
	}()
	send := func(chunk []byte) error {
		var head [4]byte
		binary.LittleEndian.PutUint32(head[:], uint32(len(chunk)/2))
		if _, err := in.Write(head[:]); err != nil {
			return err
		}
		_, err := in.Write(chunk[:len(chunk)/2*2])
		return err
	}
	for chunk := range audio {
		if len(chunk) > 1 && send(chunk) != nil {
			for range audio { // the reader reports the failure
			}
			return
		}
	}
	_ = send(nil) // end of dictation
}

func addBuffer(i int) {
	h := voice.headers[i]
	h.Flags &^= whdrDone
	pWaveAdd.Call(voice.handle, ptr(h), unsafe.Sizeof(*h))
}

func openMicrophone() error {
	f := waveFormat{Tag: 1, Channels: 1, Rate: sampleRate, BytesPerSec: sampleRate * 2, Align: 2, Bits: 16}
	r, _, _ := pWaveOpen.Call(ptr(&voice.handle), uintptr(0xFFFFFFFF) /*WAVE_MAPPER*/, ptr(&f), 0, 0, 0)
	if r != 0 {
		return errors.New("میکروفن در دسترس نیست. اتصال و اجازه دسترسی در تنظیمات حریم خصوصی ویندوز را بررسی کنید.")
	}
	for i := range voice.headers {
		voice.buffers[i] = make([]byte, chunkBytes)
		voice.headers[i] = &waveHdr{Data: uintptr(unsafe.Pointer(&voice.buffers[i][0])), Length: chunkBytes}
		pWavePrepare.Call(voice.handle, ptr(voice.headers[i]), unsafe.Sizeof(waveHdr{}))
		addBuffer(i)
	}
	voice.next = 0
	pWaveStart.Call(voice.handle)
	return nil
}

// collect passes filled buffers to the recognizer, in order.
func collect(requeue bool) {
	for range voice.headers {
		h := voice.headers[voice.next]
		if h.Flags&whdrDone == 0 {
			return
		}
		data := append([]byte(nil), voice.buffers[voice.next][:h.Recorded]...)
		peak := 0
		for i := 0; i+1 < len(data); i += 2 {
			v := int(int16(binary.LittleEndian.Uint16(data[i:])))
			peak = max(peak, v, -v)
		}
		voice.level = peak
		select {
		case voice.audio <- data:
		default: // minutes behind: drop rather than freeze the window
		}
		if requeue {
			addBuffer(voice.next)
		}
		voice.next = (voice.next + 1) % len(voice.headers)
	}
}

func closeMicrophone() {
	pWaveReset.Call(voice.handle) // marks all buffers done
	collect(false)
	for _, h := range voice.headers {
		pWaveUnprepare.Call(voice.handle, ptr(h), unsafe.Sizeof(*h))
	}
	pWaveClose.Call(voice.handle)
}

// toggleVoice starts dictation, or stops it. There is no time limit.
func toggleVoice() {
	switch voice.state {
	case voiceIdle:
		if _, ok := findModel(); !ok {
			offerModel()
			return
		}
		resetWord()
		voice.level, voice.ticks, voice.live = 0, 0, liveText{}
		if err := openMicrophone(); err != nil {
			message(err.Error())
			return
		}
		voice.audio = make(chan []byte, 3000)
		voice.out = make(chan voiceMsg, 1000)
		go recognize(voice.audio, voice.out)
		voice.state = voiceRecording
		pSetTimer.Call(mainWnd, 3, 80, 0)
		showVoice()
	case voiceRecording:
		closeMicrophone()
		close(voice.audio)
		voice.state = voiceBusy
		showVoice()
	}
}

// endVoice closes the dictation; err is nil after a normal stop.
func endVoice(err error) {
	if voice.state == voiceRecording {
		closeMicrophone()
		close(voice.audio)
	}
	pKillTimer.Call(mainWnd, 3)
	voice.state = voiceIdle
	hidePopup()
	if err != nil {
		stopRecognizer()
		message("تبدیل گفتار ناموفق بود: " + err.Error())
	}
}

func voiceTimer(id uintptr) {
	if id != 3 || voice.state == voiceIdle {
		return
	}
	if voice.state == voiceRecording {
		collect(true)
	}
	// Wait while a shortcut key is held, so typing cannot trigger shortcuts.
	if down(0x11) || down(0x12) || down(0x5B) || down(0x5C) {
		return
	}
	done := false
	for more := true; more && !done; {
		select {
		case m := <-voice.out:
			if m.err != nil {
				endVoice(m.err)
				return
			}
			for _, e := range m.events {
				voice.live.apply(e)
			}
			done = m.done
		default:
			more = false
		}
	}
	fg, _, _ := pGetForeground.Call()
	if fg != voice.window && voice.live.shown != "" {
		voice.live.interrupt()
	}
	voice.window = fg
	var back int
	var s string
	if done {
		back, s = voice.live.finish()
	} else {
		back, s = voice.live.render(cfg.Instant)
	}
	if fg != settingsWnd {
		sendEdit(back, s)
	}
	if done {
		endVoice(nil)
		return
	}
	voice.ticks++
	if s != "" || voice.ticks%10 == 0 {
		showVoice() // follow the text cursor
	}
	pInvalidateRect.Call(popup.hwnd, 0, 0)
}

// sendEdit erases backspaces characters and types s in the focused application.
func sendEdit(backspaces int, s string) {
	var in []keyInput
	add := func(vk, scan uint16, flags uint32) {
		in = append(in, keyInput{Type: 1, Vk: vk, Scan: scan, Flags: flags, Extra: ownInput})
	}
	for range backspaces {
		add(0x08, 0, 0)
		add(0x08, 0, 2)
	}
	for _, u := range utf16.Encode([]rune(s)) {
		add(0, u, 4)
		add(0, u, 4|2)
	}
	if len(in) > 0 {
		pSendInput.Call(uintptr(len(in)), ptr(&in[0]), unsafe.Sizeof(in[0]))
	}
}

// voicePanel is shown in the popup window while recording and transcribing.
func drawVoicePanel(dc uintptr, w, h int) {
	t := currentTheme(cfg.Theme)
	box(dc, rc(0, 0, w, h), scaled(14), t.Bg, t.Border)
	title, hint := "در حال شنیدن…", hotKeysVoice[cfg.VoiceKey].Name+" یا Esc: پایان"
	if voice.state == voiceBusy {
		title, hint = "در حال تکمیل متن…", "TinyASR"
	}
	text(dc, title, rc(scaled(12), scaled(6), w-scaled(12), scaled(36)), scaled(17), true, t.Fg, alignRight)
	bar := rc(scaled(14), scaled(42), w-scaled(14), scaled(50))
	box(dc, bar, scaled(8), t.Border, t.Border)
	if voice.state == voiceRecording {
		width := int(bar.R-bar.L) * min(voice.level, 12000) / 12000
		if width > 0 {
			box(dc, rc(int(bar.R)-width, int(bar.T), int(bar.R), int(bar.B)), scaled(8), t.Accent, t.Accent)
		}
	}
	text(dc, hint, rc(scaled(12), scaled(54), w-scaled(12), scaled(78)), scaled(11), false, t.Dim, alignCenter)
}

func showVoice() {
	popup.items = nil
	placePopup(scaled(250), scaled(82))
}
