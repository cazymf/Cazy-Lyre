package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type audioAnalysis struct {
	UncertainSections int `json:"uncertain_sections"`
	ReviewHistory     []struct {
		StartMs  int64 `json:"start_ms"`
		EndMs    int64 `json:"end_ms"`
		Method   string
		Proposed int
		Accepted int
	} `json:"review_history"`
	Notes      []pianoEvent
	BPM        float64
	Beats      []int64
	Key        string
	Confidence float64
	NoteCount  int
	Harmony    []struct {
		Ms    int64
		Label string
	}
}

func (a audioAnalysis) summary() string {
	bpm := "BPM unavailable"
	if a.BPM > 0 {
		bpm = fmt.Sprintf("%.0f BPM", a.BPM)
	}
	key := a.Key
	if key == "" {
		key = "key uncertain"
	}
	return fmt.Sprintf("%s · %s · %.0f%% confidence estimate · %d detected notes", bpm, key, 100*a.Confidence, a.NoteCount)
}

func (a audioAnalysis) harmonySummary() string {
	var labels []string
	for _, chord := range a.Harmony {
		labels = append(labels, chord.Label)
		if len(labels) == 8 {
			break
		}
	}
	if len(labels) == 0 {
		return "No clear major or minor triads"
	}
	return "Detected chords: " + strings.Join(labels, " · ")
}

func formatLyreEdit(events []lyreEvent) string {
	var text strings.Builder
	for _, event := range events {
		fmt.Fprintf(&text, "%d %s\r\n", event.Ms, event.Keys)
	}
	return text.String()
}

func applyLyreEdit(score lyreScore, text string) (lyreScore, error) {
	keys := make(map[byte]bool, len(pitchKeys))
	for _, note := range pitchKeys {
		keys[note.key] = true
	}
	events := make([]lyreEvent, 0, len(score.Events))
	chords := 0
	for line, value := range strings.Split(text, "\n") {
		fields := strings.Fields(strings.ToLower(value))
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return score, fmt.Errorf("line %d needs a timestamp in milliseconds and a set of lyre keys", line+1)
		}
		at, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil || at < 0 || at > math.MaxInt32 || (len(events) > 0 && at <= events[len(events)-1].Ms) {
			return score, fmt.Errorf("line %d needs a nonnegative timestamp later than the previous timestamp", line+1)
		}
		for i := range fields[1] {
			key := fields[1][i]
			if !keys[key] || strings.IndexByte(fields[1], key) != i {
				return score, fmt.Errorf("line %d contains an invalid or repeated lyre key", line+1)
			}
		}
		if len(fields[1]) > 1 {
			chords++
		}
		events = append(events, lyreEvent{Ms: at, Keys: fields[1]})
	}
	if len(events) == 0 {
		return score, fmt.Errorf("enter at least one playable event")
	}
	score.Events, score.Chords, score.DurationMs = events, chords, events[len(events)-1].Ms
	return score, nil
}
