package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unsafe"
)

var automaticModes = []struct{ id, label string }{
	{"auto-fast", "Fast Automatic"},
	{"auto-high", "High Accuracy Automatic"},
	{"auto-maximum", "Maximum Accuracy Automatic"},
	{"auto-balanced", "Balanced Automatic"},
	{"auto-extreme", "Extreme Automatic"},
	{"auto-insane", "Insane Automatic"},
	{"auto-convergence", "Convergence Automatic"},
}

var automaticMode = 1
var lyreExpert bool
var lyreAutomatic automaticPreview
var automaticCancel context.CancelFunc
var automaticPlaybackSpeed = 1.0

func chooseAutomaticMode(index int) {
	if !app.lyreBusy && index >= 0 && index < len(automaticModes) && index != automaticMode {
		automaticMode = index
		status("Click Convert to use " + automaticModes[index].label + ".")
	}
}

func showAutomaticModes() {
	if app.lyreBusy {
		return
	}
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	for i := 3; i < len(automaticModes); i++ {
		flags := uintptr(0)
		if i == automaticMode {
			flags = 8
		}
		user32.NewProc("AppendMenuW").Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(utf(automaticModes[i].label))))
	}
	var cursor point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&cursor)))
	id, _, _ := user32.NewProc("TrackPopupMenu").Call(menu, 0x100, uintptr(cursor.X), uintptr(cursor.Y), 0, app.hwnd, 0)
	chooseAutomaticMode(int(id) - 1)
}

func scoreForPlayback(score lyreScore, speed float64) lyreScore {
	if speed == 1 {
		return score
	}
	events := make([]lyreEvent, len(score.Events))
	for i, event := range score.Events {
		events[i] = lyreEvent{Ms: int64(math.Round(float64(event.Ms) / speed)), Keys: event.Keys}
	}
	score.Events = events
	score.DurationMs = int64(math.Round(float64(score.DurationMs) / speed))
	return score
}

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
	return prepareAutomaticAudioContext(context.Background(), path, profile, progress)
}

func prepareAutomaticAudioContext(ctx context.Context, path, profile string, progress func(string)) (automaticPreview, error) {
	if err := ctx.Err(); err != nil {
		return automaticPreview{}, err
	}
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
		cachePath, cacheErr := audioStoredAnalysis(path, profile)
		if cacheErr != nil {
			return automaticPreview{}, cacheErr
		}
		if entry, err := os.Stat(cachePath); err == nil && entry.Size() <= 32<<20 {
			if raw, err := os.ReadFile(cachePath); err == nil {
				cached = json.Unmarshal(raw, &analysis) == nil && len(analysis.Notes) != 0
			}
		}
		if !cached {
			analysis, err = analyzeAudioContext(ctx, path, profile, "mix", progress)
		}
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
		if !cached {
			saveAudioAnalysis(cachePath, analysis)
		}
	}
	if err := ctx.Err(); err != nil {
		return automaticPreview{}, err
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
	ctx, cancel := context.WithCancel(context.Background())
	automaticCancel = cancel
	stopLyrePreview()
	app.lyreBusy = true
	status("Converting with " + profile.label + "…")
	go func() {
		defer cancel()
		preview, err := prepareAutomaticAudioContext(ctx, path, profile.id, func(msg string) {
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
	button(hdc, "lyre-youtube", "YOUTUBE LINK", 472, 304, 146, 42, 0)
	textDraw(hdc, name, 629, 308, maxInt(0, w-848), 33, palette.white, app.subFont, DT_LEFT)
	modeWidth := (width - 56) / 3
	for i, mode := range automaticModes[:3] {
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
	if app.lyreBusy && automaticCancel != nil {
		button(hdc, "auto-cancel", "CANCEL", 473, 404, 115, 40, 0)
	} else if findAudioEngine() != "" {
		label := "MORE ACCURACY MODES"
		if automaticMode >= 3 {
			label = automaticModes[automaticMode].label + " ▼"
		}
		button(hdc, "auto-more", label, w-280, 404, 230, 40, 0)
	}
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
	if a := app.lyrePrepared.Audio; a != nil && len(a.ReviewHistory) > 0 && lyreAutomatic.Limit == "" {
		accepted := 0
		for _, entry := range a.ReviewHistory {
			accepted += entry.Accepted
		}
		textDraw(hdc, fmt.Sprintf("Reviewed %d passages · %d corroborated additions", len(a.ReviewHistory), accepted),
			304, 578, width-42, 26, palette.muted, app.subFont, DT_LEFT)
	}
	button(hdc, "lyre-preview", "▶ PLAY", 304, 617, 135, 34, 2)
	button(hdc, "lyre-preview-stop", "■ STOP", 448, 617, 110, 34, 3)
	button(hdc, "lyre-export", "EXPORT TO LIBRARY", 569, 617, 197, 34, 0)
	button(hdc, "auto-speed", fmt.Sprintf("SPEED %.2f×", automaticPlaybackSpeed), 777, 617, 146, 34, 0)
}
