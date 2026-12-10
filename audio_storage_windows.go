package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func audioStorageRoot() (string, error) {
	if path := os.Getenv("CAZY_LYRE_STORAGE"); path != "" {
		if !filepath.IsAbs(path) || (!strings.EqualFold(filepath.VolumeName(path), "G:") &&
			!strings.EqualFold(filepath.VolumeName(path), "E:")) {
			return "", errors.New("CAZY_LYRE_STORAGE must be an absolute path on G: or E:")
		}
		return filepath.Clean(path), nil
	}
	for _, drive := range []string{`G:\`, `E:\`} {
		if info, err := os.Stat(drive); err == nil && info.IsDir() {
			return filepath.Join(drive, "CAZY Lyre Audio"), nil
		}
	}
	return "", errors.New("connect G: or E: for local audio conversion")
}

func audioStoredAnalysis(path, profile string) (string, error) {
	if os.Getenv("CAZY_LYRE_DISABLE_CACHE") == "1" {
		return "", nil
	}
	dir, err := audioStorageRoot()
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	digest := sha256.New()
	fmt.Fprintf(digest, "%s:%s:", lyreVersion, profile)
	if _, err := io.Copy(digest, f); err != nil {
		return "", err
	}
	return filepath.Join(dir, "analysis-cache", hex.EncodeToString(digest.Sum(nil))+".json"), nil
}

func saveAudioAnalysis(path string, result audioAnalysis) {
	if path == "" || len(result.Notes) == 0 {
		return
	}
	dir := filepath.Dir(path)
	data, err := json.Marshal(result)
	if err != nil || os.MkdirAll(dir, 0700) != nil || writeLibrary(path, data) != nil {
		return
	}
	pruneAudioCache(dir)
}

func pruneAudioCache(dir string) {
	const limit = 256 << 20
	entries, _ := os.ReadDir(dir)
	var files []os.FileInfo
	var total int64
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || len(id) != 64 {
			continue
		}
		if _, err := hex.DecodeString(id); err != nil {
			continue
		}
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
			files = append(files, info)
			total += info.Size()
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime().Before(files[j].ModTime()) })
	for _, info := range files {
		if total <= limit {
			break
		}
		if os.Remove(filepath.Join(dir, info.Name())) == nil {
			total -= info.Size()
		}
	}
}
