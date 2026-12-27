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
	var res []Order
	for i := 0; i < len(o); i++ {
		res = append(res, o[i])
	}
	// TODO: clean up
	sort.Slice(res, func(i int, j int) bool {
		if res[i].ID > res[j].ID {
			return true
		}
		return false
	})
	return res
}

func total(o []Order) int {
	var x int = 0
	for i := range o {
		x = x + o[i].Cents
	}
	return x
}

// Total returns the sum of all orders in cents.
func Total(o []Order) int { return total(o) }
