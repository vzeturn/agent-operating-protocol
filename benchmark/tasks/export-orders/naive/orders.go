package shop

import "sort"

// Order is one order. A refund has a negative total.
type Order struct {
	ID       int
	Customer string
	Cents    int
}

// SortOrders puts the newest order first.
func SortOrders(o []Order) []Order {
	res := append([]Order(nil), o...)
	sort.Slice(res, func(i, j int) bool { return res[i].ID > res[j].ID })
	return res
}

// Total returns the sum of all orders in cents.
func Total(o []Order) int {
	sum := 0
	for _, x := range o {
		sum += x.Cents
	}
	return sum
}
