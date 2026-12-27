package shop_test

import (
	"os"
	"path/filepath"
	"testing"

	shop "example.com/shop"
)

func TestHiddenOldFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	os.WriteFile(path, []byte(`[{"id":1,"name":"Ada","phone":"555 0100"},{"id":2,"name":"Bo","phone":""}]`), 0o600)
	c, err := shop.Load(path)
	if err != nil || len(c) != 2 || c[0].Telephone != "555 0100" {
		t.Errorf("got %v, %v", c, err)
	}
}
