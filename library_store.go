package main

import (
	"os"
	"path/filepath"
)

func writeLibrary(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".library-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
