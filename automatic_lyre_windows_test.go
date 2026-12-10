package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAutomaticImportConvertPreviewPlay(t *testing.T) {
	dir := os.Getenv("CAZY_AUDIO_FIXTURES")
	if dir == "" {
		t.Skip("set CAZY_AUDIO_FIXTURES to the benchmark MP3 directory")
	}
	t.Setenv("CAZY_LYRE_STORAGE", t.TempDir())
	priorApp, priorMode, priorExpert, priorPreview := app, automaticMode, lyreExpert, lyreAutomatic
	t.Cleanup(func() {
		stopLyrePreview()
		app, automaticMode, lyreExpert, lyreAutomatic = priorApp, priorMode, priorExpert, priorPreview
	})
	path := filepath.Join(dir, "electronic.mp3")
	app.page = "lyre"
	lyreExpert = false
	automaticMode = 1
	importLyreSource(path)
	if !automaticLyrePage() || !strings.Contains(app.status, "Click Convert") {
		t.Fatalf("import did not offer automatic conversion: %q", app.status)
	}

	for _, id := range []string{"auto-high", "auto-fast", "auto-maximum"} {
		t.Run(id, func(t *testing.T) {
			click(id)
			click("lyre-convert")
			if !app.lyreBusy {
				t.Fatalf("automatic conversion did not start: %s", app.status)
			}
			timeout := time.After(90 * time.Second)
			for app.lyreBusy {
				select {
				case result := <-lyreResults:
					if result.Err != nil {
						t.Fatal(result.Err)
					}
					lyreResults <- result
					winProc(0, WM_APP+3, 0, 0)
				case update := <-creativeProgress:
					t.Log(update)
				case <-timeout:
					t.Fatal("conversion timed out")
				}
			}
			if !automaticLyrePage() || len(app.lyrePrepared.Events) < 15 ||
				len(lyreAutomatic.Candidates) == 0 || lyreAutomatic.Selected != 0 {
				t.Fatalf("automatic preview not selected: %s", app.status)
			}
			if len(lyreAutomatic.Candidates) > 1 {
				click("auto-preview-1")
				if lyreAutomatic.Selected != 1 {
					t.Fatal("alternative preview was not selected")
				}
				click("auto-preview-0")
			}
			if id == "auto-high" {
				playAutomaticTestPreview(t)
			}
		})
	}
}

func playAutomaticTestPreview(t *testing.T) {
	t.Helper()
	original := playLyrePreview
	t.Cleanup(func() { playLyrePreview = original })
	playLyrePreview = func(ctx context.Context, score lyreScore) error {
		actions := previewActions(score)
		var deadlines []time.Time
		var messages []uintptr
		err := dispatchPreview(ctx, actions, func(_ context.Context, at time.Time) bool {
			deadlines = append(deadlines, at)
			return true
		}, func(message uintptr) { messages = append(messages, message) })
		if err != nil {
			return err
		}
		if len(actions) == 0 || len(messages) != len(actions) || len(deadlines) != len(actions) {
			return fmt.Errorf("offline playback dropped actions")
		}
		for i, act := range actions {
			if deadlines[i].Sub(deadlines[0]).Milliseconds() != act.at-actions[0].at ||
				int((messages[i]>>8)&0x7f) != act.pitch || (messages[i]&0xff == 0x90) != act.on {
				return fmt.Errorf("offline MIDI schedule diverged at event %d", i)
			}
		}
		return nil
	}
	click("lyre-preview")
	if app.lyrePreviewCancel == nil {
		t.Fatal("Play did not start the offline scheduler")
	}
	select {
	case result := <-previewResults:
		if result.Err != nil {
			t.Fatal(result.Err)
		}
		previewResults <- result
		winProc(0, WM_APP+4, 0, 0)
	case <-time.After(15 * time.Second):
		t.Fatal("offline playback did not finish")
	}
	if app.lyrePreviewCancel != nil || !strings.Contains(app.status, "Preview finished") {
		t.Fatalf("playback result was not applied: %q", app.status)
	}
}

func TestAutomaticRefinesWeakPassages(t *testing.T) {
	dir := os.Getenv("CAZY_AUDIO_FIXTURES")
	if dir == "" {
		t.Skip("set CAZY_AUDIO_FIXTURES to the benchmark MP3 directory")
	}
	t.Setenv("CAZY_LYRE_STORAGE", t.TempDir())
	path := filepath.Join(dir, "recorded-nutcracker.mp3")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skip("run the benchmark with --real to prepare this public fixture")
	}
	firstPass := 0
	preview, err := prepareAutomaticAudio(path, "auto-high", func(stage string) {
		if strings.Contains(stage, "Refining passage") {
			firstPass++
		}
	})
	if err != nil || firstPass == 0 || preview.Limit == "" || len(preview.Candidates) == 0 {
		t.Fatalf("refinement or uncertainty missing: %d refinement updates, %q, %v", firstPass, preview.Limit, err)
	}
	automaticAudioCache.Lock()
	automaticAudioCache.path = ""
	automaticAudioCache.Unlock()
	cached, err := prepareAutomaticAudio(path, "auto-high", func(stage string) {
		if strings.Contains(stage, "Decoding audio") {
			t.Error("repeat conversion decoded the unchanged source")
		}
	})
	if err != nil || len(cached.Candidates) != len(preview.Candidates) {
		t.Fatalf("cached arrangement differs: %v", err)
	}
	deep, err := prepareAutomaticAudio(path, "auto-extreme", nil)
	if err != nil || len(deep.Candidates) == 0 || len(deep.Candidates[0].Score.Audio.ReviewHistory) == 0 {
		t.Fatalf("independent review did not return its evidence history: %v", err)
	}
}

func TestIndependentPlaybackSpeedAndCancelledWork(t *testing.T) {
	original := lyreScore{Events: []lyreEvent{{Ms: 0, Keys: "z"}, {Ms: 201, Keys: "x"}}, DurationMs: 201}
	faster := scoreForPlayback(original, 2)
	if faster.Events[1].Ms != 101 || faster.DurationMs != 101 || original.Events[1].Ms != 201 {
		t.Fatalf("playback modified original score or mis-scaled timing: %+v", faster)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := prepareAutomaticAudioContext(ctx, "", "auto-convergence", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request did work: %v", err)
	}
}
