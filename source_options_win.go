//go:build windows

package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unsafe"
)

//go:embed audio_focus.py
var audioFocusScript []byte
var selectedTrack int
var audioFocus = "mix"

func focusAudio(ctx context.Context, path, dir, focus string) (string, error) {
	if focus == "" || focus == "mix" {
		return path, nil
	}
	py := filepath.Join(filepath.Dir(findAudioEngine()), "python.exe")
	script := filepath.Join(dir, "audio_focus.py")
	if err := os.WriteFile(script, audioFocusScript, 0600); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, "focused.wav")
	cmd := exec.CommandContext(ctx, py, script, path, dest, focus)
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("audio focus failed: %v: %s", err, output)
	}
	return dest, nil
}

func trackNotes(notes []pianoEvent, track int) []pianoEvent {
	if track == 0 {
		return notes
	}
	out := make([]pianoEvent, 0)
	for _, n := range notes {
		if n.Track == track {
			out = append(out, n)
		}
	}
	return out
}

func sourceOptions() {
	if app.lyreBusy {
		status("Finish the conversion first.")
		return
	}
	path := app.lyreSelectedPath
	if path == "" {
		status("Import a song first.")
		return
	}
	ext := strings.ToLower(filepath.Ext(path))
	midi := ext == ".mid" || ext == ".midi"
	var notes []pianoEvent
	menu, _, _ := user32.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user32.NewProc("DestroyMenu").Call(menu)
	add := func(id int, label string, checked bool) {
		flags := uintptr(0)
		if checked {
			flags = 8
		}
		user32.NewProc("AppendMenuW").Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(utf(label))))
	}
	if midi {
		var err error
		notes, err = parseMIDIFile(path)
		if err != nil {
			status(err.Error())
			return
		}
		counts := map[int]int{}
		for _, n := range notes {
			counts[n.Track]++
		}
		add(1, "All MIDI tracks", selectedTrack == 0)
		for t := 1; t <= 500; t++ {
			if counts[t] > 0 {
				add(100+t, fmt.Sprintf("Track %d (%d notes)", t, counts[t]), selectedTrack == t)
			}
		}
	} else {
		add(1, "Full mix", audioFocus == "mix")
		add(2, "Lead focus (audio, experimental)", audioFocus == "lead")
		add(3, "Backing focus (audio, experimental)", audioFocus == "backing")
		if audioInput(path) || (isVideoPath(path) && app.videoMode == videoAudio) {
			for i, profile := range audioProfiles {
				add(10+i, profile.label, selectedAudioProfile == profile.id)
			}
		}
	}
	add(4, "Listen to source (10 seconds)", false)
	if len(app.lyrePrepared.Events) > 0 {
		add(5, "Listen to arranged lyre (10 seconds)", false)
	}
	var pt point
	user32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pt)))
	id, _, _ := user32.NewProc("TrackPopupMenu").Call(menu, 0x100, uintptr(pt.X), uintptr(pt.Y), 0, app.hwnd, 0)
	if id == 0 {
		return
	}
	if id == 4 || id == 5 {
		auditionSource(path, trackNotes(notes, selectedTrack), id == 5)
		return
	}
	if midi {
		selectedTrack = 0
		if id > 100 {
			selectedTrack = int(id) - 100
		}
	} else if id >= 10 && id < 10+uintptr(len(audioProfiles)) {
		selectedAudioProfile = audioProfiles[id-10].id
		save()
	} else {
		audioFocus = map[uintptr]string{1: "mix", 2: "lead", 3: "backing"}[id]
	}
	clearLyrePrepared()
	status("Source changed. Prepare the preview to hear the new arrangement.")
}

func auditionSource(path string, notes []pianoEvent, arranged bool) {
	offset, err := parseLyreStartTime(getText(app.lyreOffset))
	if err != nil {
		status(err.Error())
		return
	}
	stopLyrePreview()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	app.lyrePreviewCancel = cancel
	id := app.lyrePreviewID
	hwnd := app.hwnd
	score := app.lyrePrepared
	go func() {
		defer cancel()
		var err error
		if arranged || len(notes) > 0 {
			var actions []midiPreviewAction
			if arranged {
				for _, a := range previewActions(score) {
					if a.at < 10000 {
						actions = append(actions, a)
					}
				}
			} else {
				for _, n := range notes {
					ms := n.Ms - offset
					if ms >= 0 && ms < 10000 {
						actions = append(actions, midiPreviewAction{ms, n.Pitch, true}, midiPreviewAction{ms + 120, n.Pitch, false})
					}
				}
				sort.SliceStable(actions, func(i, j int) bool { return actions[i].at < actions[j].at })
			}
			err = playActions(ctx, actions)
		} else {
			py := videoPython()
			if py == "" {
				py = filepath.Join(filepath.Dir(findAudioEngine()), "python.exe")
			}
			cmd := exec.CommandContext(ctx, py, "-c", sourceClipPython, path, fmt.Sprint(offset))
			if out, e := cmd.CombinedOutput(); e != nil {
				err = fmt.Errorf("source preview: %v %s", e, out)
			}
		}
		previewResults <- previewResult{ID: id, Err: err}
		pPostMessageW.Call(hwnd, WM_APP+4, 0, 0)
	}()
}

const sourceClipPython = `import sys, tempfile, os, winsound
with tempfile.TemporaryDirectory() as temp:
    dest=os.path.join(temp,"preview.wav")
    try:
        import imageio_ffmpeg, subprocess
        subprocess.run([imageio_ffmpeg.get_ffmpeg_exe(),"-v","error","-ss",str(int(sys.argv[2])/1000),"-i",sys.argv[1],"-t","10","-vn","-ac","1","-ar","22050",dest],check=True)
    except ImportError:
        import librosa, soundfile as sf
        y,sr=librosa.load(sys.argv[1],offset=int(sys.argv[2])/1000,duration=10)
        sf.write(dest,y,sr)
    winsound.PlaySound(dest,winsound.SND_FILENAME)
`
