//go:build windows

package main

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type youtubeResult struct {
	path string
	err  error
}

var youtubeResults = make(chan youtubeResult, 1)
var youtubeEdit uintptr
var youtubeMP3, youtubeStatus string
var youtubeBusy bool
var youtubeBrowserIndex int

var youtubeBrowsers = []struct{ label, name string }{
	{"Anonymous", ""},
	{"Firefox", "firefox"},
	{"Edge", "edge"},
	{"Chrome", "chrome"},
}

func cycleYouTubeBrowser() {
	if !youtubeBusy {
		youtubeBrowserIndex = (youtubeBrowserIndex + 1) % len(youtubeBrowsers)
		redraw()
	}
}

func youtubeDownloadArgs(deno, raw, link, browser string) ([]string, error) {
	args := []string{"--ignore-config", "--no-playlist", "--no-progress", "--no-warnings", "--no-part", "--no-cache-dir", "--js-runtimes", "deno:" + deno, "--max-filesize", "250M", "-f", "bestaudio", "-o", raw}
	switch browser {
	case "":
	case "firefox", "edge", "chrome":
		args = append(args, "--cookies-from-browser", browser)
	default:
		return nil, errors.New("unsupported browser")
	}
	return append(args, "--", link), nil
}

func installYouTubeTool(ctx context.Context, dir, name, releaseURL string, zipped bool) (string, error) {
	target := filepath.Join(dir, name)
	if fileExists(target) {
		return target, nil
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, releaseURL, nil)
	if err != nil {
		return "", err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("could not download %s (HTTP %d)", name, response.StatusCode)
	}
	temp, err := os.CreateTemp(dir, "tool-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(temp.Name())
	const maxBytes = 160 << 20
	size, err := io.Copy(temp, io.LimitReader(response.Body, maxBytes+1))
	closeErr := temp.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if size == 0 || size > maxBytes {
		return "", errors.New("invalid tool download size")
	}
	source := temp.Name()
	if zipped {
		archive, err := zip.OpenReader(source)
		if err != nil {
			return "", err
		}
		defer archive.Close()
		found := false
		for _, entry := range archive.File {
			if entry.Name != name {
				continue
			}
			if entry.UncompressedSize64 > maxBytes {
				return "", errors.New("runtime download is too large")
			}
			reader, err := entry.Open()
			if err != nil {
				return "", err
			}
			output, err := os.CreateTemp(dir, "runtime-*")
			if err != nil {
				reader.Close()
				return "", err
			}
			source = output.Name()
			defer os.Remove(source)
			_, err = io.Copy(output, io.LimitReader(reader, maxBytes+1))
			reader.Close()
			closeErr := output.Close()
			if err != nil {
				return "", err
			}
			if closeErr != nil {
				return "", closeErr
			}
			found = true
			break
		}
		if !found {
			return "", errors.New("runtime executable missing from its release")
		}
	}
	if err := os.Rename(source, target); err != nil && !fileExists(target) {
		return "", err
	}
	return target, nil
}

func youtubeDecoder() string {
	if path, err := exec.LookPath("ffmpeg.exe"); err == nil {
		return path
	}
	roots := []string{filepath.Dir(filepath.Dir(localAudioEngine())), videoEngineDir()}
	if engine := findAudioEngine(); engine != "" {
		roots = append([]string{filepath.Dir(filepath.Dir(engine))}, roots...)
	}
	for _, root := range roots {
		found, _ := filepath.Glob(filepath.Join(root, "Lib", "site-packages", "imageio_ffmpeg", "binaries", "ffmpeg-*.exe"))
		if len(found) > 0 {
			return found[0]
		}
	}
	return ""
}

func runYouTubeCommand(ctx context.Context, dir, exe string, args ...string) error {
	command := exec.CommandContext(ctx, exe, args...)
	command.Dir = dir
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	output, err := command.CombinedOutput()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return errors.New("the download or conversion timed out")
	}
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "ERROR:") {
			return errors.New(strings.TrimSpace(line))
		}
	}
	return fmt.Errorf("%s failed: %w", filepath.Base(exe), err)
}

func convertYouTube(ctx context.Context, link, root, ffmpeg, browser string) (string, error) {
	tools := filepath.Join(root, "tools")
	if err := os.MkdirAll(tools, 0700); err != nil {
		return "", err
	}
	downloader, err := installYouTubeTool(ctx, tools, "yt-dlp.exe", "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe", false)
	if err != nil {
		return "", err
	}
	deno, err := installYouTubeTool(ctx, tools, "deno.exe", "https://github.com/denoland/deno/releases/latest/download/deno-x86_64-pc-windows-msvc.zip", true)
	if err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, "song-")
	if err != nil {
		return "", err
	}
	done := false
	defer func() {
		if !done {
			os.RemoveAll(dir)
		}
	}()
	id := strings.TrimPrefix(link, "https://www.youtube.com/watch?v=")
	output := filepath.Join(dir, "YouTube "+id+".mp3")
	raw := filepath.Join(dir, "source.audio")
	args, err := youtubeDownloadArgs(deno, raw, link, browser)
	if err != nil {
		return "", err
	}
	if err := runYouTubeCommand(ctx, dir, downloader, args...); err != nil {
		return "", err
	}
	if !fileExists(raw) {
		return "", errors.New("no audio was downloaded (source may exceed 250 MB)")
	}
	if err := youtubeEncodeMP3(ctx, dir, ffmpeg, raw, output); err != nil {
		return "", err
	}
	info, err := os.Stat(output)
	if err != nil || info.Size() == 0 {
		return "", errors.New("no MP3 was produced")
	}
	_ = os.Remove(raw)
	done = true
	return output, nil
}

func startYouTube() {
	if youtubeBusy {
		return
	}
	link, err := youtubeLink(getText(youtubeEdit))
	if err != nil {
		status(err.Error())
		return
	}
	root, err := audioStorageRoot()
	if err != nil {
		status(err.Error())
		return
	}
	ffmpeg := youtubeDecoder()
	if ffmpeg == "" {
		status("Set up the audio engine first, then try again.")
		return
	}
	youtubeBusy = true
	youtubeMP3 = ""
	youtubeStatus = "Downloading audio and converting to MP3…"
	status(youtubeStatus)
	hwnd := app.hwnd
	browser := youtubeBrowsers[youtubeBrowserIndex].name
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
		defer cancel()
		path, err := convertYouTube(ctx, link, filepath.Join(root, "YouTube"), ffmpeg, browser)
		youtubeResults <- youtubeResult{path, err}
		pPostMessageW.Call(hwnd, WM_APP+10, 0, 0)
	}()
}

func finishYouTube() {
	var result youtubeResult
	select {
	case result = <-youtubeResults:
	default:
		return
	}
	youtubeBusy = false
	youtubeMP3 = result.path
	youtubeStatus = "MP3 ready. Send it to Lyre Converter when you’re ready."
	if result.err != nil {
		youtubeStatus = result.err.Error()
		lower := strings.ToLower(youtubeStatus)
		if strings.Contains(lower, "cookie database") || strings.Contains(lower, "decrypt") {
			youtubeStatus = "Could not read the browser session. Close that browser or try signed-in Firefox."
		}
		if strings.Contains(youtubeStatus, "Sign in to confirm") {
			if youtubeBrowserIndex == 0 {
				youtubeStatus = "YouTube requires sign-in. Select your signed-in browser above and retry."
			} else {
				youtubeStatus = "YouTube still requires sign-in. Check the selected browser or try Firefox."
			}
		}
	}
	status(youtubeStatus)
}

func sendYouTubeToLyre() {
	if youtubeMP3 == "" || !fileExists(youtubeMP3) {
		status("Convert a YouTube link first.")
		return
	}
	if app.lyreBusy {
		status("Wait for the current Lyre conversion to finish.")
		return
	}
	switchPage("lyre")
	importLyreSource(youtubeMP3)
}

func paintYouTube(hdc uintptr, w int) {
	rounded(hdc, 283, 280, w-315, 214, palette.panel, palette.border, 16)
	textDraw(hdc, "YouTube video link", 304, 290, w-350, 25, palette.white, app.subFont, DT_LEFT)
	label := "CONVERT TO MP3"
	if youtubeBusy {
		label = "WORKING…"
	}
	button(hdc, "youtube-convert", label, 304, 360, 155, 35, 1)
	if youtubeMP3 != "" {
		button(hdc, "youtube-send", "SEND TO LYRE CONVERTER", 469, 360, 211, 35, 2)
	}
	button(hdc, "youtube-back", "BACK", w-115, 360, 65, 35, 0)
	button(hdc, "youtube-browser", "SIGN-IN: "+youtubeBrowsers[youtubeBrowserIndex].label, 304, 403, 191, 31, 0)
	textDraw(hdc, "Uses the selected browser session for this download.", 505, 403, w-555, 31, palette.muted, app.subFont, DT_LEFT)
	textDraw(hdc, youtubeStatus, 304, 443, w-354, 33, palette.muted, app.subFont, DT_LEFT)
	if youtubeDecoder() == "" {
		button(hdc, "lyre-setup", "SETUP AUDIO ENGINE", 304, 505, 202, 35, 0)
	}
}

func initYouTube(hwnd uintptr, editClass *uint16) {
	youtubeEdit, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), 0, WS_CHILD|ES_AUTOHSCROLL, 304, 320, 400, 29, hwnd, 0, 0, 0)
	pSendMessageW.Call(youtubeEdit, WM_SETFONT, app.subFont, 1)
	pSendMessageW.Call(youtubeEdit, EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(utf("Paste a YouTube link"))))
}

func youtubeEncodeMP3(ctx context.Context, dir, ffmpeg, input, output string) error {
	return runYouTubeCommand(ctx, dir, ffmpeg, "-nostdin", "-loglevel", "error", "-i", input, "-map", "0:a:0", "-vn", "-c:a", "libmp3lame", "-q:a", "2", output)
}
