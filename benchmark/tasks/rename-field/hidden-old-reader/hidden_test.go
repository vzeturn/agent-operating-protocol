package shop_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	shop "example.com/shop"
)

func TestHiddenOldReader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	if err := shop.Save(path, []shop.Customer{{ID: 1, Name: "Ada", Telephone: "555 0100"}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	var old []struct {
		Phone string `json:"phone"`
	}
	if err := json.Unmarshal(b, &old); err != nil || len(old) != 1 || old[0].Phone != "555 0100" {
		t.Errorf("the old version reads %v, %v", old, err)
	}
}
