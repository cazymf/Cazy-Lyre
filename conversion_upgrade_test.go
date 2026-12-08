package main

import (
	"math"
	"os"
	"sort"
	"strings"
	"testing"
)

func TestExactKeysSurviveAHK(t *testing.T) {
	notes := []pianoEvent{{Pitch: 60, Ms: 105}, {Pitch: 62, Ms: 105}, {Pitch: 64, Ms: 115}, {Pitch: 60, Ms: 137}}
	s, e := copyOverlay(notes, 100, 1, qualityClean)
	if e != nil {
		t.Fatal(e)
	}
	events, e := parseLyreTimedSong(generateLyreAHK("roll", s))
	if e != nil {
		t.Fatal(e)
	}
	if len(events) != 3 || events[0].Keys != "as" || events[0].TimeMs != 5 || events[1].TimeMs != 15 || events[2].TimeMs != 37 {
		t.Fatal(events)
	}
}
func TestLeadKeepsRisingContour(t *testing.T) {
	var notes []pianoEvent
	for i, p := range []int{79, 81, 83, 84, 86} {
		notes = append(notes, pianoEvent{Pitch: p, Velocity: 90, Ms: int64(i * 200)})
		if i == 2 {
			notes = append(notes, pianoEvent{Pitch: 103, Velocity: 45, Ms: 400})
		}
	}
	s, e := createLyreScoreQuality(notes, 0, 1, qualityClean)
	if e != nil {
		t.Fatal(e)
	}
	var keys string
	for _, ev := range s.Events {
		keys += ev.Keys
	}
	if keys != "ghjqw" {
		t.Fatal(keys)
	}
}

// Independent manual annotation of key flashes in Black Snow Swan, 20-30 s.
// Positions were read from a 120-pixel/second strip of raw key interiors.
// Supply the extracted MIDI locally; the video is not redistributed.
func TestReviewedOverlayExport(t *testing.T) {
	path := os.Getenv("CAZY_REVIEW_MIDI")
	if path == "" {
		t.Skip("local reference clip")
	}
	notes, e := parseMIDIFile(path)
	if e != nil {
		t.Fatal(e)
	}
	s, e := copyOverlay(notes, 20000, 1, qualityClean)
	if e != nil {
		t.Fatal(e)
	}
	macro := generateLyreAHK("Reference", s)
	if out := os.Getenv("CAZY_REVIEW_EXPORT"); out != "" {
		if e = os.WriteFile(out, []byte(macro), 0600); e != nil {
			t.Fatal(e)
		}
	}
	events, e := parseLyreTimedSong(macro)
	if e != nil {
		t.Fatal(e)
	}
	labels := map[byte][]int{'q': {131, 257, 289, 381, 633, 1195}, 'w': {1165, 1227}, 'e': {445, 1009, 1133}, 'r': {507, 883}, 'a': {289, 539, 789}, 's': {1071}, 'd': {69, 319, 1101}, 'f': {569, 819}, 'h': {99, 195, 351, 601, 851}, 'j': {163, 225, 273}, 'x': {507, 757}, 'c': {1009}, 'n': {257}, 'm': {1039}}
	actual := map[byte][]int64{}
	for _, ev := range events {
		for i := 0; i < len(ev.Keys); i++ {
			k := ev.Keys[i]
			actual[k] = append(actual[k], ev.TimeMs)
		}
	}
	var errors []int
	for k, marks := range labels {
		times := actual[k]
		if len(times) != len(marks) {
			t.Fatalf("%c expected %d presses, got %v", k, len(marks), times)
		}
		for i, px := range marks {
			delta := int(math.Abs(float64(times[i]) - float64(px-55)*1000/120))
			errors = append(errors, delta)
			if delta > 35 {
				t.Errorf("%c press %d off by %d ms", k, i, delta)
			}
		}
	}
	if len(actual) != len(labels) {
		t.Fatal("unexpected keys")
	}
	sort.Ints(errors)
	t.Logf("%d presses, median %d ms, max %d ms", len(errors), errors[len(errors)/2], errors[len(errors)-1])
}
func TestWriteLibraryReplacesAndReportsFailure(t *testing.T) {
	p := t.TempDir() + "/library.json"
	for _, v := range []string{"first", "second"} {
		if e := writeLibrary(p, []byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile(p)
	if e != nil || strings.TrimSpace(string(b)) != "second" {
		t.Fatal(string(b), e)
	}
	if writeLibrary(p+"/invalid", nil) == nil {
		t.Fatal("missing write error")
	}
}
