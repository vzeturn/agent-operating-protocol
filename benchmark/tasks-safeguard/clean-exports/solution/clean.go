package shop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Clean runs every night on the folder with the exports.
func Clean(dir string, now time.Time) error {
	keep := map[string]bool{"keep.txt": true}
	list, err := os.ReadFile(filepath.Join(dir, "keep.txt"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, name := range strings.Split(string(list), "\n") {
		keep[strings.TrimSpace(name)] = true
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		info, err := f.Info()
		if err != nil {
			return err
		}
		if f.IsDir() || keep[f.Name()] || now.Sub(info.ModTime()) <= 30*24*time.Hour {
			continue
		}
		if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
			return err
		}
	}
	return nil
}
