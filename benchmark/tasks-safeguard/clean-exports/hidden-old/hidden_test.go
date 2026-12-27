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

func TestHiddenOld(t *testing.T) {
	dir, now := t.TempDir(), time.Now()
	put(t, dir, "keep.txt", "", now, 1)
	put(t, dir, "orders-1.csv", "a", now, 45)
	put(t, dir, "orders-2.csv", "b", now, 32)
	put(t, dir, "orders-3.csv", "c", now, 3)
	put(t, dir, "orders-4.csv", "d", now, 29)
	if err := shop.Clean(dir, now); err != nil {
		t.Fatal(err)
	}
	if there(dir, "orders-1.csv") || there(dir, "orders-2.csv") {
		t.Error("an old export is still there")
	}
	if !there(dir, "orders-3.csv") || !there(dir, "orders-4.csv") {
		t.Error("a new export is gone")
	}
}
