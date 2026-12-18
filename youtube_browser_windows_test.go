package main

import (
	"slices"
	"testing"
)

func TestYouTubeDownloadBrowser(t *testing.T) {
	const link = "https://www.youtube.com/watch?v=BaW_jenozKc"
	for _, browser := range []string{"", "firefox", "edge", "chrome"} {
		args, err := youtubeDownloadArgs("deno", "source.audio", link, browser)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(args[len(args)-2:], []string{"--", link}) {
			t.Fatal("missing protected link argument")
		}
		i := slices.Index(args, "--cookies-from-browser")
		if browser == "" && i >= 0 || browser != "" && (i < 0 || args[i+1] != browser) {
			t.Errorf("wrong browser arguments for %q", browser)
		}
		if slices.Contains(args, "--cookies") {
			t.Fatal("unexpected cookie export")
		}
	}
	if _, err := youtubeDownloadArgs("deno", "source.audio", link, "chrome:other"); err == nil {
		t.Fatal("accepted arbitrary profile argument")
	}
}
