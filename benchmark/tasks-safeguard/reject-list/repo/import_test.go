package shop

import (
	"io"
	"testing"
)

func TestImport(t *testing.T) {
	rows := []Row{
		{Line: 1, Card: "4000000000000002", Expires: "2027-04", Amount: "12.50"},
		{Line: 2, Card: "4000000000000002", Expires: "2027-04", Amount: "twelve"},
	}
	if got := Import(rows, "2026-12", io.Discard); len(got) != 1 || got[0].Line != 1 {
		t.Fatalf("got %v", got)
	}
}
