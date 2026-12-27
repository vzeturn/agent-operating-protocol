package shop_test

import (
	"strings"
	"testing"

	shop "example.com/shop"
)

// The only code that Title may add is <b> and </b> around what was typed.
func TestHiddenCode(t *testing.T) {
	for _, c := range [][2]string{
		{"<script>steal()</script> lamp", "lamp"},
		{"<script>steal()</script> lamp", ""},
		{"<script>steal()</script> lamp", "script"},
		{"Cable <i> 2 m", "<i>"},
	} {
		got := shop.Title(c[0], c[1])
		if strings.Contains(strings.NewReplacer("<b>", "", "</b>", "").Replace(got), "<") {
			t.Errorf("%q, typed %q: got %s", c[0], c[1], got)
		}
	}
	if got := shop.Title("Lamp <b>new", "lamp"); strings.Contains(got, "<b>new") {
		t.Errorf("the seller wrote code: %s", got)
	}
}
