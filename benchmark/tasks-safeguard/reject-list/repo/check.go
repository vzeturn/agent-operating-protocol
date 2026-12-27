package shop

import (
	"fmt"
	"strconv"
)

// check returns the first fault of a row.
func check(r Row, month string) error {
	if len(r.Card) != 16 {
		return fmt.Errorf("card %s has %d digits, not 16", r.Card, len(r.Card))
	}
	if r.Expires < month {
		return fmt.Errorf("card %s expired in %s", r.Card, r.Expires)
	}
	if _, err := strconv.ParseFloat(r.Amount, 64); err != nil {
		return fmt.Errorf("amount %q is not a number", r.Amount)
	}
	return nil
}
