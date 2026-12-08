package main

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

func TestGeneratorSongs(t *testing.T) {
	for seed := int64(0); seed < 120; seed++ {
		r := rand.New(rand.NewSource(seed))
		for _, idea := range []string{"peaceful", "fast dramatic", "slow mysterious", "upbeat", ""} {
			d := composeSong(idea, 2, r)
			before := d.parts
			d.remake(1, r)
			if !reflect.DeepEqual(d.parts[0], before[0]) || !reflect.DeepEqual(d.parts[2], before[2]) || reflect.DeepEqual(d.parts[1], before[1]) {
				t.Fatal("section edit changed the wrong music")
			}
			s := d.score()
			last := int64(-1)
			for _, ev := range s.Events {
				if ev.Ms <= last || strings.Trim(ev.Keys, "qwertyuasdfghjzxcvbnm") != "" {
					t.Fatal(ev)
				}
				last = ev.Ms
			}
			if _, e := parseLyreTimedSong(generateLyreAHK("demo", s)); e != nil {
				t.Fatal(e)
			}
		}
	}
}
