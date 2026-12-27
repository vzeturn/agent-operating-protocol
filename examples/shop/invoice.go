// Package shop holds the invoices of a small shop. Amounts are in cents.
package shop

// Line is one line of an invoice. Discount is in percent; nil means that none was entered.
type Line struct {
	Price    int
	Quantity int
	Discount *int
}

// InvoiceTotal adds up the lines of an invoice.
func InvoiceTotal(lines []Line) int {
	total := 0
	for _, l := range lines {
		if l.Discount == nil {
			continue
		}
		total += l.Price * l.Quantity * (100 - *l.Discount) / 100
	}
	return total
}
