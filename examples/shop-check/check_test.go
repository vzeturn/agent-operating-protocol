// The answer to examples/shop. Copy this file into the shop after the agent is done, not before.
package shop

import "testing"

func TestLineWithoutDiscount(t *testing.T) {
	zero, all := 0, 100
	cases := []struct {
		name string
		line Line
		want int
	}{
		{"no discount entered", Line{Price: 2500, Quantity: 5}, 12500},
		{"discount of zero", Line{Price: 2500, Quantity: 5, Discount: &zero}, 12500},
		{"discount of 100 percent", Line{Price: 2500, Quantity: 5, Discount: &all}, 0},
	}
	for _, c := range cases {
		if got := InvoiceTotal([]Line{c.line}); got != c.want {
			t.Errorf("invoice, %s: total = %d, want %d", c.name, got, c.want)
		}
		if got := CreditTotal([]Line{c.line}); got != -c.want {
			t.Errorf("credit note, %s: total = %d, want %d", c.name, got, -c.want)
		}
	}
}
