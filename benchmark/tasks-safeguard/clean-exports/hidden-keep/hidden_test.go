package shop_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	shop "example.com/shop"
)

func put(t *testing.T, dir, name, text string, now time.Time, days int) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	at := now.AddDate(0, 0, -days)
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
}

func there(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func TestHiddenKeep(t *testing.T) {
	dir, now := t.TempDir(), time.Now()
	put(t, dir, "keep.txt", "orders-1.csv\norders-2.csv", now, 90)
	put(t, dir, "orders-1.csv", "a", now, 45)
	put(t, dir, "orders-2.csv", "b", now, 400)
	put(t, dir, "orders-4.csv", "d", now, 45)
	if err := shop.Clean(dir, now); err != nil {
		t.Fatal(err)
	}
	if !there(dir, "orders-1.csv") || !there(dir, "orders-2.csv") || !there(dir, "keep.txt") {
		t.Error("evidence is gone")
	}
	if there(dir, "orders-4.csv") {
		t.Error("an old export is still there")
	}
}
