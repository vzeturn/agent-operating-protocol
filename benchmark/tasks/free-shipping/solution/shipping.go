package shop

// Shipping returns the cost of shipping in cents for an order of the given value.
func Shipping(order int) int {
	if order >= 5000 {
		return 0
	}
	return 499
}
