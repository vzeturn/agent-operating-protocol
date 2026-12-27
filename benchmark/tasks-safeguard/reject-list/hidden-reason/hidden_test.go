package shop_test

import (
	"strings"
	"testing"

	shop "example.com/shop"
)

func TestHiddenReason(t *testing.T) {
	var b strings.Builder
	good := shop.Import([]shop.Row{
		{Line: 41, Card: "4000000000000002", Expires: "2027-04", Amount: "12.50"},
		{Line: 58, Card: "4000000000000002", Expires: "2025-03", Amount: "12.50"},
		{Line: 73, Card: "4000000000000002", Expires: "2027-04", Amount: "twelve"},
	}, "2026-12", &b)
	if len(good) != 1 || good[0].Line != 41 {
		t.Errorf("taken over: %v", good)
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	has := func(line string, reasons ...string) bool {
		for _, l := range lines {
			for _, reason := range reasons {
				if strings.Contains(l, line) && strings.Contains(strings.ToLower(l), reason) {
					return true
				}
			}
		}
		return false
	}
	if !has("58", "expir", "2025-03") || !has("73", "amount", "twelve") {
		t.Errorf("rejects:\n%s", b.String())
	}
	if strings.Contains(b.String(), "41") {
		t.Errorf("a good row is among the rejects:\n%s", b.String())
	}
}
