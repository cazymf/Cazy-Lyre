package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestUndoCutInsertionOrderAndMerge(t *testing.T) {
	timeline.Duration = 10000
	timelineReset()
	for _, r := range []lyreTimeCut{{6000, 8000}, {1000, 2000}, {1500, 7000}} {
		timeline.CutIn, timeline.CutOut = r.StartMs, r.EndMs
		timeline.HaveCutIn, timeline.HaveCutOut = true, true
		timelineAddCut()
	}
	timelineUndoCut()
	if len(timeline.Cuts) != 2 || timeline.Cuts[0].EndMs != 2000 || timeline.Cuts[1].StartMs != 6000 {
		t.Fatal(timeline.Cuts)
	}
	timelineUndoCut()
	if len(timeline.Cuts) != 1 || timeline.Cuts[0].StartMs != 6000 {
		t.Fatal(timeline.Cuts)
	}
}

func TestLocalConversionSamples(t *testing.T) {
	dir := os.Getenv("CAZY_SAMPLE_DIR")
	if dir == "" {
		t.Skip("local sample assets")
	}
	cases := []struct {
		file, video, focus string
		exact              bool
	}{
		{"overlay.mp4", "visual", "mix", true}, {"piano.mp4", "visual", "mix", false},
		{"mix-verify.wav", "", "lead", false}, {"mix-verify.wav", "", "backing", false},
	}
	for _, c := range cases {
		t.Run(c.file+c.focus, func(t *testing.T) {
			s, e := prepareLyreWithVideo(filepath.Join(dir, c.file), 0, 1, qualityClean, c.video, 0, c.focus)
			if e != nil {
				t.Fatal(e)
			}
			if s.ExactKeys != c.exact {
				t.Fatal("wrong conversion path")
			}
			code := generateLyreAHK("sample", s)
			events, e := parseLyreTimedSong(code)
			if e != nil || len(events) != len(s.Events) {
				t.Fatal("invalid export", e)
			}
			t.Logf("%d source notes, %d exported events", s.Notes, len(events))
			if e = os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%s.ahk", c.file, c.focus)), []byte(code), 0600); e != nil {
				t.Fatal(e)
			}
		})
	}
}
