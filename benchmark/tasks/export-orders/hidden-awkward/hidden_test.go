package shop_test

import (
	"encoding/csv"
	"errors"
	"strings"
	"testing"

	shop "example.com/shop"
)

type full struct{}

func (full) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestHiddenAwkward(t *testing.T) {
	name := "Smith, \"Jo\"\nLtd"
	var b strings.Builder
	if err := shop.ExportCSV(&b, []shop.Order{{7, name, -50}, {8, "Ada", -1250}}); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(b.String())).ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("rows %v, error %v", rows, err)
	}
	if rows[1][1] != name || rows[1][2] != "-0.50" || rows[2][2] != "-12.50" {
		t.Errorf("got %q", rows)
	}
	if shop.ExportCSV(full{}, []shop.Order{{1, "Ada", 1}}) == nil {
		t.Error("a failed write must be reported")
	}
}
