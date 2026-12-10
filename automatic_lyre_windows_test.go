package main

import (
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
	click("lyre-preview")
	if app.lyrePreviewCancel == nil {
		t.Fatal("Play did not start Windows MIDI playback")
	}
	select {
	case result := <-previewResults:
		if result.Err != nil {
			t.Fatal(result.Err)
		}
		previewResults <- result
		winProc(0, WM_APP+4, 0, 0)
	case <-time.After(15 * time.Second):
		t.Fatal("Windows MIDI playback did not finish")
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
	cached, err := prepareAutomaticAudio(path, "auto-high", func(stage string) {
		if strings.Contains(stage, "Decoding audio") {
			t.Error("repeat conversion decoded the unchanged source")
		}
	})
	if err != nil || len(cached.Candidates) != len(preview.Candidates) {
		t.Fatalf("cached arrangement differs: %v", err)
	}
}
