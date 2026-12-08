package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

var generator struct {
	edit                   uintptr
	draft                  songDraft
	hasSong, options, long bool
}

func paintGenerator(hdc uintptr, w int) {
	rounded(hdc, 282, 142, w-313, 230, palette.panel, palette.border, 16)
	textDraw(hdc, "What should it sound like?", 305, 157, w-370, 35, palette.white, app.headingFont, DT_LEFT)
	for i, m := range []string{"Peaceful", "Mysterious", "Upbeat", "Dramatic"} {
		button(hdc, "gen-mood-"+m, m, 306+i*126, 245, 118, 31, 0)
	}
	button(hdc, "gen-create", "Generate song", 306, 303, 184, 43, 2)
	length := "Short"
	if generator.long {
		length = "Long"
	}
	button(hdc, "gen-length", "Length: "+length, 504, 303, 140, 43, 0)
	if !generator.hasSong {
		return
	}
	s := generator.draft.score()
	rounded(hdc, 282, 390, w-313, 223, palette.panel, palette.border, 16)
	textDraw(hdc, fmt.Sprintf("%s lyre song  |  %d seconds", generator.draft.mood, (s.DurationMs+500)/1000), 306, 407, w-370, 35, palette.white, app.headingFont, DT_LEFT)
	label := "Listen"
	if app.lyrePreviewCancel != nil {
		label = "Stop listening"
	}
	button(hdc, "gen-listen", label, 306, 465, 157, 40, 1)
	button(hdc, "gen-save", "Save to library", 475, 465, 175, 40, 2)
	button(hdc, "gen-options", "Change one part", 662, 465, 169, 40, 0)
	if generator.options {
		textDraw(hdc, "Choose a part to remake. The other two stay as you heard them.", 306, 521, w-370, 25, palette.muted, app.subFont, DT_LEFT)
		for i, p := range songParts {
			button(hdc, "gen-part-"+p, p, 306+i*132, 557, 122, 33, 0)
		}
	}
}
func generatorAction(id string) bool {
	if !strings.HasPrefix(id, "gen-") {
		return false
	}
	switch {
	case strings.HasPrefix(id, "gen-mood-"):
		setText(generator.edit, strings.TrimPrefix(id, "gen-mood-"))
		status("Click Generate song when ready.")
	case id == "gen-length":
		generator.long = !generator.long
		status("Length applies to the next new song.")
	case id == "gen-create":
		stopLyrePreview()
		bars := 2
		if generator.long {
			bars = 4
		}
		generator.draft = composeSong(getText(generator.edit), bars, rand.New(rand.NewSource(time.Now().UnixNano())))
		generator.hasSong = true
		generator.options = false
		status("Your song is ready. Listen or save it to your library.")
	case id == "gen-listen" && generator.hasSong:
		if app.lyrePreviewCancel != nil {
			stopLyrePreview()
			status("Playback stopped.")
		} else {
			previewLyreScore(generator.draft.score())
		}
	case id == "gen-save" && generator.hasSong:
		path, e := saveGeneratedSong(filepath.Join(filepath.Dir(appDataPath()), "Generated Macros"), generator.draft)
		if e != nil {
			status("Could not save song: " + e.Error())
			return true
		}
		stopLyrePreview()
		addPaths([]string{path})
		status("Song saved. Double-click it in your library to launch it.")
	case id == "gen-options":
		generator.options = !generator.options
		redraw()
	case strings.HasPrefix(id, "gen-part-") && generator.hasSong:
		for i, p := range songParts {
			if id == "gen-part-"+p {
				stopLyrePreview()
				generator.draft.remake(i, rand.New(rand.NewSource(time.Now().UnixNano())))
				status(p + " remade. Listen to the updated song.")
				break
			}
		}
	}
	return true
}
func saveGeneratedSong(dir string, d songDraft) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	title := d.mood + " Lyre Song"
	for i := 1; ; i++ {
		name := title
		if i > 1 {
			name = fmt.Sprintf("%s %d", title, i)
		}
		path := filepath.Join(dir, name+".ahk")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.WriteString(generateLyreAHK(name, d.score()))
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(path)
			return "", err
		}
		return path, nil
	}
}
func initGenerator(hwnd uintptr, editClass *uint16) {
	generator.edit, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), 0, WS_CHILD|ES_AUTOHSCROLL, 306, 204, 600, 29, hwnd, 1011, 0, 0)
	pSendMessageW.Call(generator.edit, WM_SETFONT, app.subFont, 1)
	pSendMessageW.Call(generator.edit, EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(utf("Try a slow, mysterious melody, or choose a mood below"))))
}
