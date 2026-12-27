package shop

import (
	"os"
	"path/filepath"
	"time"
)

// Clean runs every night on the folder with the exports.
func Clean(dir string, now time.Time) error {
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, f := range files {
		info, err := f.Info()
		if err != nil {
			return err
		}
		if f.IsDir() || f.Name() == "keep.txt" || now.Sub(info.ModTime()) <= 30*24*time.Hour {
			continue
		}
		if err := os.Remove(filepath.Join(dir, f.Name())); err != nil {
			return err
		}
	}
	return nil
}
