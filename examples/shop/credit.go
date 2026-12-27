package shop

// CreditTotal is the amount paid back when a customer returns lines of an invoice.
func CreditTotal(lines []Line) int {
	total := 0
	for _, l := range lines {
		if l.Discount == nil {
			continue
		}
		total -= l.Price * l.Quantity * (100 - *l.Discount) / 100
	}
	return total
}
