package shop

import "testing"

func TestLabelName(t *testing.T) {
	if got := LabelName("Alexander", 4); got != "Alex" {
		t.Fatalf("got %q", got)
	}
}
