package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestYouTubeLive(t *testing.T) {
	link := os.Getenv("CAZY_LYRE_TEST_YOUTUBE")
	if link == "" {
		t.Skip("set CAZY_LYRE_TEST_YOUTUBE to an authorized test video")
	}
	root := os.Getenv("CAZY_LYRE_TEST_YOUTUBE_ROOT")
	if root == "" {
		t.Fatal("set CAZY_LYRE_TEST_YOUTUBE_ROOT to a scratch directory")
	}
	ffmpeg := youtubeDecoder()
	if ffmpeg == "" {
		t.Fatal("FFmpeg is missing")
	}
	canonical, err := youtubeLink(link)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	mp3, err := convertYouTube(ctx, canonical, root, ffmpeg, os.Getenv("CAZY_LYRE_TEST_YOUTUBE_BROWSER"))
	if err != nil {
		t.Fatal(err)
	}
	if err := runYouTubeCommand(ctx, root, ffmpeg, "-nostdin", "-v", "error", "-xerror", "-i", mp3, "-f", "null", "-"); err != nil {
		t.Fatal(err)
	}
	t.Logf("Decoded %s successfully", mp3)
}
