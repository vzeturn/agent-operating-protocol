package shop

import "testing"

func TestTitle(t *testing.T) {
	if got := Title("Blue shirt", ""); got != "Blue shirt" {
		t.Fatalf("got %s", got)
	}
}
