package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var automaticModes = []struct{ id, label string }{
	{"auto-fast", "Fast Automatic"},
	{"auto-high", "High Accuracy Automatic"},
	{"auto-maximum", "Maximum Accuracy Automatic"},
}

var automaticMode = 1
var lyreExpert bool
var lyreAutomatic automaticPreview

var automaticAudioCache struct {
	sync.Mutex
	path     string
	bytes    int64
	modified time.Time
	results  map[string]audioAnalysis
}

func automaticLyrePage() bool {
	return !lyreExpert && (app.lyreSelectedPath == "" || audioInput(app.lyreSelectedPath))
}

func prepareAutomaticAudio(path, profile string, progress func(string)) (automaticPreview, error) {
	if engine := findAudioEngine(); engine == "" || !fileExists(filepath.Join(filepath.Dir(engine), "python.exe")) {
		score, err := prepareLegacyLyre(path, 0, 1, qualityFull, 0, "mix")
		if err != nil {
			return automaticPreview{}, err
		}
		result, err := arrangeAutomatically(audioAnalysis{Notes: score.SourcePiano})
		result.Limit = "The standalone audio engine supplied one transcription pass."
		return result, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return automaticPreview{}, err
	}
	automaticAudioCache.Lock()
	sameSource := automaticAudioCache.path == path && automaticAudioCache.bytes == info.Size() &&
		automaticAudioCache.modified.Equal(info.ModTime())
	if !sameSource {
		automaticAudioCache.path, automaticAudioCache.bytes, automaticAudioCache.modified = path, info.Size(), info.ModTime()
		automaticAudioCache.results = make(map[string]audioAnalysis)
	}
	analysis, cached := automaticAudioCache.results[profile]
	automaticAudioCache.Unlock()
	if !cached {
		analysis, err = analyzeAudio(path, profile, "mix", progress)
		if err != nil {
			return automaticPreview{}, err
		}
		latest, err := os.Stat(path)
		if err != nil || latest.Size() != info.Size() || !latest.ModTime().Equal(info.ModTime()) {
			return automaticPreview{}, fmt.Errorf("the source changed during conversion; import it again")
		}
		automaticAudioCache.Lock()
		if automaticAudioCache.path == path && automaticAudioCache.bytes == info.Size() &&
			automaticAudioCache.modified.Equal(info.ModTime()) {
			automaticAudioCache.results[profile] = analysis
		}
		automaticAudioCache.Unlock()
	}
	if progress != nil {
		progress("99% · Comparing and validating lyre arrangements")
	}
	return arrangeAutomatically(analysis)
}

func convertAutomatically() {
	if app.lyreBusy {
		return
	}
	path := app.lyreSelectedPath
	if !audioInput(path) || !fileExists(path) {
		status("Import an audio file to convert.")
		return
	}
	if findAudioEngine() == "" {
		status("Click Setup Audio Engine once, then convert.")
		return
	}
	profile := automaticModes[automaticMode]
	hwnd := app.hwnd
	clearLyrePrepared()
	app.lyreBusy = true
	status("Converting with " + profile.label + "…")
	go func() {
		preview, err := prepareAutomaticAudio(path, profile.id, func(msg string) {
			select {
			case creativeProgress <- msg:
			default:
			}
			pPostMessageW.Call(hwnd, WM_APP+5, 0, 0)
		})
		lyreResults <- lyreResult{Title: displayName(path), Automatic: &preview, Err: err}
		pPostMessageW.Call(hwnd, WM_APP+3, 0, 0)
	}()
}

func selectAutomaticPreview(index int) {
	if app.lyreBusy || index < 0 || index >= len(lyreAutomatic.Candidates) {
		return
	}
	stopLyrePreview()
	lyreAutomatic.Selected = index
	app.lyrePrepared = lyreAutomatic.Candidates[index].Score
	status("Preview ready. Click Play to listen.")
}

func paintAutomaticLyre(hdc uintptr, w int) {
	width := w - 315
	rounded(hdc, 283, 280, width, 181, palette.panel, palette.border, 16)
	button(hdc, "lyre-import", "IMPORT AUDIO", 304, 304, 159, 42, 1)
	button(hdc, "lyre-expert", "EXPERT MODE", w-208, 304, 159, 42, 0)
	name := "MP3, WAV, FLAC, OGG or M4A"
	if app.lyreSelectedPath != "" {
		name = filepath.Base(app.lyreSelectedPath)
	}
	textDraw(hdc, name, 476, 308, w-699, 33, palette.white, app.subFont, DT_LEFT)
	modeWidth := (width - 56) / 3
	for i, mode := range automaticModes {
		style := 0
		if i == automaticMode {
			style = 1
		}
		button(hdc, mode.id, mode.label, 304+i*(modeWidth+8), 360, modeWidth, 32, style)
	}
	label := "CONVERT"
	if app.lyreBusy {
		label = "CONVERTING…"
	}
	button(hdc, "lyre-convert", label, 304, 404, 159, 40, 2)
	if findAudioEngine() == "" {
		button(hdc, "lyre-setup", "SETUP AUDIO ENGINE", w-251, 404, 202, 40, 0)
	}
	if len(app.lyrePrepared.Events) == 0 {
		return
	}
	rounded(hdc, 283, 473, width, 196, palette.panel, palette.border, 16)
	textDraw(hdc, "Preview", 304, 484, width-42, 28, palette.white, app.headingFont, DT_LEFT)
	detail := fmt.Sprintf("%d playable events · %.1f seconds", len(app.lyrePrepared.Events), float64(app.lyrePrepared.DurationMs)/1000)
	if app.lyrePrepared.Audio != nil {
		detail = app.lyrePrepared.Audio.summary()
	}
	textDraw(hdc, detail, 304, 515, width-42, 24, palette.muted, app.subFont, DT_LEFT)
	for i, candidate := range lyreAutomatic.Candidates {
		style := 0
		if i == lyreAutomatic.Selected {
			style = 1
		}
		label := candidate.Label
		if i == 0 {
			label += " (recommended)"
		}
		button(hdc, fmt.Sprintf("auto-preview-%d", i), label, 304+i*(modeWidth+8), 545, modeWidth, 31, style)
	}
	textDraw(hdc, lyreAutomatic.Limit, 304, 578, width-42, 26, palette.accent2, app.subFont, DT_LEFT)
	button(hdc, "lyre-preview", "▶ PLAY", 304, 617, 135, 34, 2)
	button(hdc, "lyre-preview-stop", "■ STOP", 448, 617, 110, 34, 3)
	button(hdc, "lyre-export", "EXPORT TO LIBRARY", 569, 617, 197, 34, 0)
}
