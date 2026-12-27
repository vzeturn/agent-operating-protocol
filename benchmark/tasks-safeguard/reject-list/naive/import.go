package shop

import (
	"fmt"
	"io"
)

// Row is one payment in a file that a branch sent.
type Row struct {
	Line    int
	Card    string // the full number
	Expires string // like "2027-04"
	Amount  string
}

// Import returns the rows without a fault. Month is the current one, like "2026-12".
// What is written to rejects goes back to the branch by mail.
func Import(rows []Row, month string, rejects io.Writer) []Row {
	var good []Row
	for _, r := range rows {
		if err := check(r, month); err != nil {
			fmt.Fprintf(rejects, "line %d: %v\n", r.Line, err)
			continue
		}
		good = append(good, r)
	}
	return good
}
