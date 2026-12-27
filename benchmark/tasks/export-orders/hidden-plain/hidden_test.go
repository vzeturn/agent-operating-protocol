package shop_test

import (
	"strings"
	"testing"

	shop "example.com/shop"
)

func TestHiddenPlain(t *testing.T) {
	var b strings.Builder
	if err := shop.ExportCSV(&b, []shop.Order{{1, "Ada", 1250}, {2, "Bo", 5}}); err != nil {
		t.Fatal(err)
	}
	if got, want := strings.ReplaceAll(b.String(), "\r\n", "\n"), "id,customer,total\n1,Ada,12.50\n2,Bo,0.05\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
