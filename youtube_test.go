package main

import "testing"

func TestYouTubeLink(t *testing.T) {
	const canonical = "https://www.youtube.com/watch?v=BaW_jenozKc"
	for _, input := range []string{canonical + "&list=PL123", "https://youtu.be/BaW_jenozKc?t=5", "https://m.youtube.com/shorts/BaW_jenozKc"} {
		if result, err := youtubeLink(input); err != nil || result != canonical {
			t.Errorf("%q: %q %v", input, result, err)
		}
	}
	for _, input := range []string{"https://youtube.com.evil.example/watch?v=BaW_jenozKc", "https://youtube.com/playlist?list=123", "https://youtube.com@evil.example/watch?v=BaW_jenozKc", "--exec calc", "https://youtu.be/123"} {
		if _, err := youtubeLink(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
