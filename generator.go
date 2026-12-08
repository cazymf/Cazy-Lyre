package main

import (
	"math/rand"
	"strings"
)

var songParts = []string{"Intro", "Chorus", "Ending"}

type songDraft struct {
	mood    string
	beat    int64
	bars    int
	offsets [3]int
	motif   [8]int
	parts   [3][]lyreEvent
}

func songMood(idea string) string {
	words := strings.FieldsFunc(strings.ToLower(idea), func(r rune) bool { return r < 'a' || r > 'z' })
	for _, word := range words {
		switch word {
		case "mysterious", "dark", "minor", "haunting", "sad":
			return "Mysterious"
		case "upbeat", "happy", "bright", "bouncy", "cheerful":
			return "Upbeat"
		case "dramatic", "epic", "battle", "heroic", "intense":
			return "Dramatic"
		case "calm", "peaceful", "soft", "gentle", "relaxing":
			return "Peaceful"
		}
	}
	return "Peaceful"
}
func composeSong(idea string, bars int, r *rand.Rand) songDraft {
	mood := songMood(idea)
	beat := map[string]int64{"Peaceful": 720, "Upbeat": 445, "Dramatic": 490, "Mysterious": 625}[mood]
	words := strings.ToLower(idea)
	if strings.Contains(words, "slow") {
		beat += 120
	}
	if strings.Contains(words, "fast") {
		beat -= 80
	}
	d := songDraft{mood: mood, beat: beat, bars: bars}
	for i := 1; i < len(d.motif); i++ {
		d.motif[i] = d.motif[i-1] + r.Intn(5) - 2
		if d.motif[i] < 0 {
			d.motif[i] += 3
		}
		if d.motif[i] > 6 {
			d.motif[i] -= 3
		}
	}
	for section := range d.parts {
		d.remake(section, r)
	}
	return d
}

// All indexes are diatonic scale degrees on the physical 21-key lyre.
func (d *songDraft) remake(section int, r *rand.Rand) {
	root := 0
	if d.mood == "Mysterious" || d.mood == "Dramatic" {
		root = 5
	}
	count := d.bars
	if section == 1 {
		count *= 2
	}
	progression := []int{0, 3, 5, 4}
	offset := r.Intn(len(progression))
	if len(d.parts[section]) > 0 {
		offset = (d.offsets[section] + 1 + r.Intn(len(progression)-1)) % len(progression)
	}
	d.offsets[section] = offset
	var events []lyreEvent
	for bar := 0; bar < count; bar++ {
		chord := progression[(bar+offset)%len(progression)]
		for beat := 0; beat < 4; beat++ {
			degree := d.motif[(bar%2)*4+beat] + chord
			if bar%2 != 0 && beat == 2 {
				degree += r.Intn(3) - 1
			}
			if section == 1 {
				degree += 2
			}
			if section == 2 && beat == 3 && bar == count-1 {
				degree = 0
				chord = 0
			}
			pitch := 7 + root + degree
			if pitch > 20 {
				pitch -= 7
			}
			keys := string(pitchKeys[pitch].key)
			if beat == 0 || (section == 1 && beat == 2) {
				keys = string(pitchKeys[(root+chord)%7].key) + keys
			}
			at := int64(bar*4+beat) * d.beat
			events = append(events, lyreEvent{Ms: at, Keys: keys})
			if section == 1 && beat%2 == 1 && r.Intn(3) != 0 {
				next := pitch - 1
				if next < 0 {
					next = 0
				}
				events = append(events, lyreEvent{Ms: at + d.beat/2, Keys: string(pitchKeys[next].key)})
			}
		}
	}
	d.parts[section] = events
}
func (d songDraft) score() lyreScore {
	s := lyreScore{Quality: qualityFull, PlaybackSpeed: 1}
	var offset int64
	for i, part := range d.parts {
		for _, ev := range part {
			ev.Ms += offset
			s.Events = append(s.Events, ev)
			s.Notes += len(ev.Keys)
			if len(ev.Keys) > 1 {
				s.Chords++
			}
			s.DurationMs = ev.Ms
		}
		offset += int64(d.bars*4) * d.beat
		if i == 1 {
			offset += int64(d.bars*4) * d.beat
		}
	}
	return s
}
