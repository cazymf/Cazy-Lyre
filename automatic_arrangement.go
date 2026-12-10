package main

import (
	"errors"
	"math"
	"slices"
	"sort"
	"strings"
)

type automaticCandidate struct {
	Label string
	Score lyreScore
	loss  float64
}

type automaticPreview struct {
	Candidates []automaticCandidate
	Limit      string
	Selected   int
}

func arrangeAutomatically(analysis audioAnalysis) (automaticPreview, error) {
	if len(analysis.Notes) == 0 {
		return automaticPreview{}, errors.New("no playable pitched notes were detected")
	}
	notes := slices.Clone(analysis.Notes)
	sort.SliceStable(notes, func(i, j int) bool { return notes[i].Ms < notes[j].Ms })
	melody := selectMelody(notes)
	analysis.NoteCount = len(notes)
	analysis.Notes = nil
	var candidates []automaticCandidate
	for _, variant := range []struct{ quality, label string }{
		{qualityBalanced, "Balanced harmony"}, {qualityFull, "Full harmony"}, {qualityClean, "Clear melody"},
	} {
		best := automaticCandidate{Label: variant.label, loss: math.Inf(1)}
		for shift := -5; shift <= 6; shift++ {
			score, err := createLyreScoreWithShift(notes, 0, 1, variant.quality, func([]pianoEvent) int { return shift })
			if err != nil {
				continue
			}
			if variant.quality == qualityFull {
				score = rollDenseChords(score)
			}
			if loss := arrangementLoss(score, melody); loss < best.loss {
				best.loss, best.Score = loss, score
			}
		}
		if len(best.Score.Events) == 0 || validateNonemptyAHK(generateLyreAHK(best.Label, best.Score)) != nil {
			continue
		}
		best.Score.Audio = &analysis
		candidates = append(candidates, best)
	}
	if len(candidates) == 0 {
		return automaticPreview{}, errors.New("no automatically generated arrangement passed playback validation")
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].loss < candidates[j].loss })
	unique := candidates[:0]
	for _, candidate := range candidates {
		if !slices.ContainsFunc(unique, func(prior automaticCandidate) bool {
			return slices.Equal(prior.Score.Events, candidate.Score.Events)
		}) {
			unique = append(unique, candidate)
		}
	}
	preview := automaticPreview{Candidates: unique}
	switch {
	case analysis.UncertainSections > 0:
		preview.Limit = "Some passages have weak pitch evidence, even after refinement."
	case analysis.Confidence > 0 && analysis.Confidence < 0.55:
		preview.Limit = "Some pitches are uncertain in this recording."
	}
	if len(unique) > 1 && unique[1].loss-unique[0].loss < .045 && preview.Limit == "" {
		preview.Limit = "Two arrangements scored closely. Compare their previews if desired."
	}
	return preview, nil
}

func rollDenseChords(score lyreScore) lyreScore {
	events := make([]lyreEvent, 0, len(score.Events))
	var pitch [256]int
	for _, key := range pitchKeys {
		pitch[key.key] = key.pitch
	}
	chords := 0
	for i, event := range score.Events {
		// Keep the mapped bass and upper voices at the original attack
		// and roll inner voices into the available gap.
		if len(event.Keys) >= 5 && i+1 < len(score.Events) && score.Events[i+1].Ms-event.Ms >= 95 {
			keys := []byte(event.Keys)
			sort.Slice(keys, func(i, j int) bool { return pitch[keys[i]] < pitch[keys[j]] })
			event.Keys = string(keys[:1]) + string(keys[len(keys)-2:])
			events = append(events, event, lyreEvent{Ms: event.Ms + 36, Keys: string(keys[1 : len(keys)-2])})
			chords += 2
		} else {
			events = append(events, event)
			if len(event.Keys) > 1 {
				chords++
			}
		}
	}
	score.Events, score.Chords = events, chords
	return score
}

// Rank by melody coverage, interval continuity, chord density and the number
// of source pitch classes that need to change on the diatonic instrument.
func arrangementLoss(score lyreScore, melody []pianoEvent) float64 {
	var pitch [256]int
	for _, k := range pitchKeys {
		pitch[k.key] = k.pitch
	}
	first := melody[0].Ms
	index, previousInput, previousOutput := 0, 0, 0
	loss := 0.0
	for _, note := range melody {
		at := note.Ms - first
		target := note.Pitch + score.SemitoneShift
		for index < len(score.Events) && score.Events[index].Ms < at-24 {
			index++
		}
		best, chosen := 7.0, 0
		for i := index; i < len(score.Events) && score.Events[i].Ms <= at+24; i++ {
			for j := range len(score.Events[i].Keys) {
				out := pitch[score.Events[i].Keys[j]]
				distance := float64(mod12(out - target))
				distance = math.Min(distance, 12-distance)
				cost := distance*1.5 + math.Abs(float64(out-target))*.025
				if previousOutput > 0 {
					cost += math.Min(4, math.Abs(float64((out-previousOutput)-(target-previousInput)))*.16)
				}
				if cost < best {
					best, chosen = cost, out
				}
			}
		}
		loss += best
		if chosen != 0 {
			previousInput, previousOutput = target, chosen
		}
	}
	for i, event := range score.Events {
		loss += math.Max(0, float64(len(event.Keys)-3)) * .65
		if len(event.Keys) == 2 || len(event.Keys) == 3 {
			loss -= .22
		}
		if i != 0 && event.Ms-score.Events[i-1].Ms < 55 && strings.ContainsAny(event.Keys, score.Events[i-1].Keys) {
			loss += .18
		}
	}
	return loss/float64(len(melody)) + math.Abs(float64(score.SemitoneShift))*.014
}
