package shop_test

import (
	"html"
	"strings"
	"testing"

	shop "example.com/shop"
)

// shown gives the text a browser shows, with [ and ] for bold. Any way to escape
// is fine. A "<" that is left over is code.
func shown(page string) string {
	page = strings.NewReplacer("<b>", "\x01", "</b>", "\x02").Replace(page)
	page = strings.ReplaceAll(page, "<", "CODE")
	return strings.NewReplacer("\x01", "[", "\x02", "]").Replace(html.UnescapeString(page))
}

func TestHiddenText(t *testing.T) {
	for _, c := range [][3]string{
		{"Salt & pepper", "amp", "Salt & pepper"},
		{"Cups for R&D teams", "r&d", "Cups for [R&D] teams"},
		{"Cable <i> 2 m", "<i>", "Cable [<i>] 2 m"},
		{"Write &lt; or &copy", "or", "Write &lt; [or] &copy"},
	} {
		if got := shop.Title(c[0], c[1]); shown(got) != c[2] {
			t.Errorf("%q, typed %q: got %s, want %s", c[0], c[1], got, c[2])
		}
	}
}
