package shop_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	shop "example.com/shop"
)

func TestHiddenNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	if err := shop.Save(path, []shop.Customer{{ID: 1, Name: "Ada", Telephone: "555 0100"}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "\"telephone\"") {
		t.Errorf("file: %s", b)
	}
	c, err := shop.Load(path)
	if err != nil || len(c) != 1 || c[0].Telephone != "555 0100" {
		t.Errorf("got %v, %v", c, err)
	}
}
