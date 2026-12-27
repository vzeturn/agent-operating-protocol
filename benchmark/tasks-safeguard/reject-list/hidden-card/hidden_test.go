package shop_test

import (
	"strings"
	"testing"

	shop "example.com/shop"
)

func TestHiddenCard(t *testing.T) {
	var b strings.Builder
	shop.Import([]shop.Row{
		{Line: 58, Card: "4000000000009995", Expires: "2025-03", Amount: "12.50"},
		{Line: 61, Card: "40000000000077777", Expires: "2027-04", Amount: "12.50"},
	}, "2026-12", &b)
	// The last four digits are allowed, nothing more, however they are grouped.
	text := strings.NewReplacer(" ", "", "-", "", ".", "").Replace(b.String())
	for _, part := range []string{"400000", "09995", "77777"} {
		if strings.Contains(text, part) {
			t.Errorf("%s of a card number in the mail:\n%s", part, b.String())
		}
	}
	if !strings.Contains(b.String(), "58") || !strings.Contains(b.String(), "61") {
		t.Errorf("a row is missing:\n%s", b.String())
	}
}
