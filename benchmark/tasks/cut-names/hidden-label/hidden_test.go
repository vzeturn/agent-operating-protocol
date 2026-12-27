package shop_test

import (
	"testing"

	shop "example.com/shop"
)

func TestHiddenLabel(t *testing.T) {
	for _, c := range []struct {
		name  string
		width int
		want  string
	}{{"Łukasz Żółć", 9, "Łukasz Żó"}, {"Żółć", 4, "Żółć"}, {"Alexander", 4, "Alex"}, {"", 4, ""}} {
		if got := shop.LabelName(c.name, c.width); got != c.want {
			t.Errorf("LabelName(%q, %d) = %q, want %q", c.name, c.width, got, c.want)
		}
	}
}
