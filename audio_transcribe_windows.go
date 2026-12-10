package main

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed audio_transcribe.py
var audioTranscriptionScript []byte

func audioWorkerThreads() string {
	// MEMORYSTATUSEX: two DWORDs followed by seven uint64 values.
	var memory [8]uint64
	memory[0] = uint64(unsafe.Sizeof(memory))
	status, _, _ := k32.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&memory[0])))
	threads := 2
	if status != 0 && (memory[2] < 8<<30 || memory[0]>>32 >= 80) {
		threads = 1
	}
	if limit, err := strconv.Atoi(os.Getenv("CAZY_LYRE_CPU_THREADS")); err == nil && limit > 0 && limit < threads {
		threads = limit
	}
	return strconv.Itoa(threads)
}

var audioProfiles = []struct{ id, label string }{
	{"fast", "Fast"}, {"balanced", "Balanced"}, {"high", "High Accuracy"}, {"maximum", "Maximum Accuracy"},
}

var selectedAudioProfile = "balanced"
var lyreEditControl uintptr

func initLyreEdit(hwnd uintptr, editClass *uint16) {
	lyreEditControl, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), 0,
		WS_CHILD|WS_VSCROLL|ES_MULTILINE|ES_AUTOVSCROLL|ES_WANTRETURN,
		306, 206, 600, 400, hwnd, 1012, 0, 0)
	pSendMessageW.Call(lyreEditControl, WM_SETFONT, app.subFont, 1)
	pSendMessageW.Call(lyreEditControl, 0x00c5 /* EM_LIMITTEXT */, 8*1024*1024, 0)
}

func layoutLyreEdit() {
	if lyreEditControl == 0 {
		return
	}
	if app.page != "lyre-edit" {
		pShowWindow.Call(lyreEditControl, SW_HIDE)
		return
	}
	pMoveWindow.Call(lyreEditControl, 305, 193, uintptr(maxInt(240, app.w-359)), uintptr(maxInt(130, app.h-312)), 1)
	pShowWindow.Call(lyreEditControl, SW_SHOW)
}

func paintLyreEdit(hdc uintptr, w, h int) {
	textDraw(hdc, "Enter one timestamp and set of lyre keys per line, in ascending order.", 305, 144, w-360, 23, palette.white, app.subFont, DT_LEFT)
	textDraw(hdc, "For example, 250 zcb plays a chord at 250 ms. Delete a line to remove the event.", 305, 168, w-360, 23, palette.muted, app.subFont, DT_LEFT)
	button(hdc, "lyre-edit-cancel", "CANCEL", 305, h-105, 120, 35, 0)
	button(hdc, "lyre-edit-apply", "APPLY TO PREVIEW", 437, h-105, 185, 35, 2)
	if analysis := app.lyrePrepared.Audio; analysis != nil {
		textDraw(hdc, analysis.harmonySummary(), 640, h-105, w-676, 35, palette.muted, app.subFont, DT_LEFT)
	}
}

func editLyreAction(id string) {
	switch id {
	case "lyre-edit":
		if app.lyreBusy || len(app.lyrePrepared.Events) == 0 || lyreEditControl == 0 {
			return
		}
		stopLyrePreview()
		setText(lyreEditControl, formatLyreEdit(app.lyrePrepared.Events))
		switchPage("lyre-edit")
		pSetFocus.Call(lyreEditControl)
	case "lyre-edit-cancel":
		switchPage("lyre")
	case "lyre-edit-apply":
		score, err := applyLyreEdit(app.lyrePrepared, getText(lyreEditControl))
		if err != nil {
			status(err.Error())
			return
		}
		app.lyrePrepared = score
		switchPage("lyre")
		status(fmt.Sprintf("Preview updated. %d timed events ready to play or export.", len(score.Events)))
	}
}

func audioInput(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a":
		return true
	}
	return false
}

func audioProfileLabel() string {
	for _, profile := range audioProfiles {
		if profile.id == selectedAudioProfile {
			return profile.label
		}
	}
	return "Balanced"
}

func analyzeAudio(path, profile, focus string, report func(string)) (audioAnalysis, error) {
	return analyzeAudioContext(context.Background(), path, profile, focus, report)
}

func analyzeAudioContext(ctx context.Context, path, profile, focus string, report func(string)) (audioAnalysis, error) {
	var result audioAnalysis
	root, err := audioStorageRoot()
	if err != nil {
		return result, err
	}
	workerRoot := filepath.Join(root, "work")
	if err := os.MkdirAll(workerRoot, 0700); err != nil {
		return result, err
	}
	if err := os.MkdirAll(filepath.Join(root, "numba"), 0700); err != nil {
		return result, err
	}
	dir, err := os.MkdirTemp(workerRoot, "transcription-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(dir)
	script := filepath.Join(dir, "audio_transcribe.py")
	if err := os.WriteFile(script, audioTranscriptionScript, 0600); err != nil {
		return result, err
	}
	if err := os.WriteFile(filepath.Join(dir, "audio_focus.py"), audioFocusScript, 0600); err != nil {
		return result, err
	}
	if focus != "lead" && focus != "backing" {
		focus = "mix"
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	dest := filepath.Join(dir, "analysis.json")
	python := filepath.Join(filepath.Dir(findAudioEngine()), "python.exe")
	cmd := exec.CommandContext(ctx, python, script, path, dest, profile, focus)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x4000} // BELOW_NORMAL_PRIORITY_CLASS
	threads := audioWorkerThreads()
	cmd.Env = append(cmd.Environ(), "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8", "TF_CPP_MIN_LOG_LEVEL=2",
		"TEMP="+dir, "TMP="+dir, "TMPDIR="+dir, "CAZY_LYRE_MODEL_DIR="+filepath.Join(root, "models"),
		"OMP_NUM_THREADS="+threads, "OPENBLAS_NUM_THREADS="+threads, "MKL_NUM_THREADS="+threads,
		"NUMBA_NUM_THREADS="+threads, "TF_NUM_INTRAOP_THREADS="+threads,
		"TF_NUM_INTEROP_THREADS=1", "NUMBA_CACHE_DIR="+filepath.Join(root, "numba"))
	if decoders, _ := filepath.Glob(filepath.Join(videoEngineDir(), "Lib", "site-packages", "imageio_ffmpeg", "binaries", "ffmpeg-*.exe")); len(decoders) > 0 {
		cmd.Env = append(cmd.Env, "CAZY_LYRE_FFMPEG="+decoders[0])
	}
	var errorLog bytes.Buffer
	cmd.Stderr = &errorLog
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return result, err
	}
	if err := cmd.Start(); err != nil {
		return result, err
	}
	output := bufio.NewScanner(stdout)
	for output.Scan() {
		if stage, ok := strings.CutPrefix(output.Text(), "CAZY_PROGRESS "); ok && report != nil {
			report(stage)
		}
	}
	if err := output.Err(); err != nil {
		cancel()
		_ = cmd.Wait()
		return result, err
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return result, fmt.Errorf("audio analysis stopped: %w", ctx.Err())
		}
		log := strings.TrimSpace(errorLog.String())
		if len(log) > 1100 {
			log = log[len(log)-1100:]
		}
		return result, fmt.Errorf("audio analysis failed: %w\n%s", err, log)
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return result, err
	}
	return result, nil
}

func prepareAudioLyre(path string, skipMs int64, speed float64, quality, profile, focus string, report func(string)) (lyreScore, error) {
	if engine := findAudioEngine(); engine == "" || !fileExists(filepath.Join(filepath.Dir(engine), "python.exe")) {
		// Keep support for standalone third-party Basic Pitch CLI installations.
		return prepareLegacyLyre(path, skipMs, speed, quality, 0, focus)
	}
	analysis, err := analyzeAudio(path, profile, focus, report)
	if err != nil {
		return lyreScore{}, err
	}
	score, err := createLyreScoreQuality(analysis.Notes, skipMs, speed, quality)
	if err == nil {
		analysis.NoteCount = len(analysis.Notes)
		analysis.Notes = nil
		score.Audio = &analysis
	}
	return score, err
}
