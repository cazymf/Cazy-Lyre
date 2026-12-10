package main

import (
	"slices"
	"testing"
)

func TestAutomaticArrangementCandidates(t *testing.T) {
	var notes []pianoEvent
	for i, top := range []int{73, 75, 77, 80, 77, 75, 73} {
		for _, pitch := range []int{49, 56, 61, 65, top} {
			notes = append(notes, pianoEvent{Ms: int64(i) * 160, Pitch: pitch, Velocity: 95})
		}
	}
	analysis := audioAnalysis{Notes: notes, UncertainSections: 1}
	reply, err := arrangeAutomatically(analysis)
	if err != nil || len(reply.Candidates) < 2 || reply.Limit == "" {
		t.Fatalf("automatic preview and alternatives: %+v, %v", reply, err)
	}
	winner := reply.Candidates[0]
	if winner.Score.SemitoneShift == 0 || winner.Score.DurationMs != 960 {
		t.Fatalf("expected transposition and intact timing, got shift %+d and duration %d ms", winner.Score.SemitoneShift, winner.Score.DurationMs)
	}
	for i, candidate := range reply.Candidates {
		events, err := parseLyreTimedSong(generateLyreAHK("Candidate", candidate.Score))
		if err != nil || len(events) < 7 || events[len(events)-1].TimeMs != 960 {
			t.Fatalf("candidate %d is not playable: %v", i, err)
		}
		if i > 0 && (candidate.loss < winner.loss || slices.Equal(candidate.Score.Events, winner.Score.Events)) {
			t.Fatalf("candidate ranking or deduplication is wrong")
		}
	}
}

func TestAutomaticChordRollPreservesAttacks(t *testing.T) {
	original := lyreScore{Events: []lyreEvent{{Ms: 0, Keys: "zxcvb"}, {Ms: 120, Keys: "zxcvb"}, {Ms: 170, Keys: "x"}}, DurationMs: 170}
	rolled := rollDenseChords(original)
	expected := []lyreEvent{{Ms: 0, Keys: "zvb"}, {Ms: 36, Keys: "xc"}, {Ms: 120, Keys: "zxcvb"}, {Ms: 170, Keys: "x"}}
	if !slices.Equal(rolled.Events, expected) || rolled.Chords != 3 || rolled.DurationMs != 170 {
		t.Fatalf("unexpected chord roll: %+v", rolled)
	}
}
