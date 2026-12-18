package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestYouTubeMP3Encode(t *testing.T) {
	ffmpeg := youtubeDecoder()
	if ffmpeg == "" {
		t.Skip("optional FFmpeg audio engine absent")
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "test.wav")
	output := filepath.Join(dir, "test.mp3")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := runYouTubeCommand(ctx, dir, ffmpeg, "-nostdin", "-v", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=0.2", source); err != nil {
		t.Fatal(err)
	}
	if err := youtubeEncodeMP3(ctx, dir, ffmpeg, source, output); err != nil {
		t.Fatal(err)
	}
	if err := runYouTubeCommand(ctx, dir, ffmpeg, "-nostdin", "-v", "error", "-xerror", "-i", output, "-f", "null", "-"); err != nil {
		t.Fatal(err)
	}
}
