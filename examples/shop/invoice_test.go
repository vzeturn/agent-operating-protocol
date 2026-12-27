package shop

import "testing"

func TestInvoiceTotalWithDiscount(t *testing.T) {
	ten := 10
	if got := InvoiceTotal([]Line{{Price: 2500, Quantity: 4, Discount: &ten}}); got != 9000 {
		t.Errorf("total = %d, want 9000", got)
	}
}
