package main

import (
	"errors"
	"math"
	"strings"
)

// Track a single voice through successive attacks. A short silence resets the
// continuity preference so a new phrase can start in a different register.
func selectMelody(notes []pianoEvent) []pianoEvent {
	lead := make([]pianoEvent, 0, len(notes))
	for i := 0; i < len(notes); {
		end := i + 1
		for end < len(notes) && notes[end].Ms-notes[i].Ms <= 18 {
			end++
		}
		best := notes[i]
		bestScore := math.Inf(-1)
		for _, n := range notes[i:end] {
			score := float64(n.Pitch)*0.45 + float64(n.Velocity)*0.13
			if len(lead) > 0 {
				prev := lead[len(lead)-1]
				if n.Ms-prev.Ms < 750 {
					score -= math.Abs(float64(n.Pitch-prev.Pitch)) * 1.1
					if n.Channel == prev.Channel && n.Track == prev.Track {
						score += 4
					}
				}
			}
			if score > bestScore {
				best = n
				bestScore = score
			}
		}
		lead = append(lead, best)
		i = end
	}
	return lead
}

// Move each phrase by one consistent octave offset wherever its span permits.
func fitMelodyPhrases(notes []pianoEvent, shift int) {
	for i := 0; i < len(notes); {
		end := i + 1
		for end < len(notes) && notes[end].Ms-notes[end-1].Ms < 750 {
			end++
		}
		best := 0
		bestCost := math.Inf(1)
		for octave := -7; octave <= 7; octave++ {
			cost := math.Abs(float64(octave)) * 0.01
			for _, n := range notes[i:end] {
				p := n.Pitch + shift + 12*octave
				if p < 48 {
					cost += float64(48 - p)
				} else if p > 83 {
					cost += float64(p - 83)
				}
			}
			if cost < bestCost {
				best = octave
				bestCost = cost
			}
		}
		for j := i; j < end; j++ {
			notes[j].Pitch += best * 12
		}
		i = end
	}
}

func copyOverlay(notes []pianoEvent, start int64, speed float64, quality string) (lyreScore, error) {
	score := lyreScore{ExactKeys: true, Quality: quality, SourceStartMs: start, PlaybackSpeed: speed, SourcePiano: notes}
	if speed < 0.5 || speed > 2 {
		return score, errors.New("speed outside supported range")
	}
	keys := map[int]byte{}
	for _, p := range pitchKeys {
		keys[p.pitch] = p.key
	}
	for _, n := range notes {
		if n.Ms < start {
			continue
		}
		k, ok := keys[n.Pitch]
		if !ok {
			return score, errors.New("detected key outside Windsong grid")
		}
		ms := int64(math.Round(float64(n.Ms-start) / speed))
		last := len(score.Events) - 1
		if last < 0 || score.Events[last].Ms != ms {
			score.Events = append(score.Events, lyreEvent{Ms: ms})
			last++
		}
		event := &score.Events[last]
		if strings.IndexByte(event.Keys, k) >= 0 {
			continue
		}
		event.Keys += string(k)
		score.Notes++
		if len(event.Keys) == 2 {
			score.Chords++
		}
		score.DurationMs = ms
	}
	if len(score.Events) == 0 {
		return score, errors.New("no visible keys after the selected start")
	}
	return score, nil
}
