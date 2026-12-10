package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledAudioProfiles(t *testing.T) {
	fixtures := os.Getenv("CAZY_AUDIO_FIXTURES")
	if fixtures == "" {
		t.Skip("set CAZY_AUDIO_FIXTURES to the benchmark directory")
	}
	fixture := filepath.Join(fixtures, "electronic.mp3")
	for _, profile := range audioProfiles {
		t.Run(profile.id, func(t *testing.T) {
			progress := 0
			score, err := prepareAudioLyre(fixture, 0, 1, qualityFull, profile.id, "mix", func(string) { progress++ })
			if err != nil {
				t.Fatal(err)
			}
			if score.Audio == nil || progress < 4 || len(score.SourcePiano) < 20 {
				t.Fatalf("missing transcription, metadata, or progress: %d progress messages", progress)
			}
			for _, n := range score.SourcePiano {
				if n.Ms < 0 || n.EndMs <= n.Ms || n.Pitch < 0 || n.Pitch > 127 {
					t.Fatalf("invalid transcribed note: %+v", n)
				}
			}
			parsed, err := parseLyreTimedSong(generateLyreAHK("Electronic", score))
			if err != nil || len(parsed) != len(score.Events) || parsed[len(parsed)-1].TimeMs != score.DurationMs {
				t.Fatalf("macro timing differs from preview: %v", err)
			}
		})
	}
}
