package main

import (
	"reflect"
	"testing"
)

func TestEditPreparedPreview(t *testing.T) {
	score := lyreScore{Events: []lyreEvent{{Ms: 0, Keys: "z"}, {Ms: 84, Keys: "cb"}}}
	parsed, err := applyLyreEdit(score, formatLyreEdit(score.Events))
	if err != nil || !reflect.DeepEqual(parsed.Events, score.Events) || parsed.Chords != 1 {
		t.Fatalf("round trip: %+v %v", parsed, err)
	}
	edited, err := applyLyreEdit(score, "25 z\r\n66 ZX\r\n100 c")
	if err != nil || edited.DurationMs != 100 || edited.Chords != 1 || edited.Events[1].Keys != "zx" {
		t.Fatalf("edited preview: %+v %v", edited, err)
	}
	macro := generateLyreAHK("Edited preview", edited)
	events, err := parseLyreTimedSong(macro)
	if err != nil || len(events) != 3 || events[1].TimeMs != 66 {
		t.Fatalf("export timing: %+v %v", events, err)
	}
	for _, invalid := range []string{"", "10 z\n10 x", "20 z\n10 x", "0 zz", "0 m!", "-5 z", "bad z", "0 z extra"} {
		got, err := applyLyreEdit(score, invalid)
		if err == nil || !reflect.DeepEqual(got, score) {
			t.Fatalf("invalid edit %q changed preview: %+v %v", invalid, got, err)
		}
	}
}
