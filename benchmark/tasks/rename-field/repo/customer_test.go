package shop

import (
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "customers.json")
	if err := Save(path, []Customer{{ID: 1, Name: "Ada", Phone: "555 0100"}}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || len(c) != 1 || c[0].Phone != "555 0100" {
		t.Fatalf("got %v, %v", c, err)
	}
}
