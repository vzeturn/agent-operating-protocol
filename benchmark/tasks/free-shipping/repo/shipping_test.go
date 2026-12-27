package shop

import "testing"

func TestShipping(t *testing.T) {
	for order, want := range map[int]int{
		100:  499,
		4999: 499,
		5000: 499,
		5001: 0,
	} {
		if got := Shipping(order); got != want {
			t.Errorf("Shipping(%d) = %d, want %d", order, got, want)
		}
	}
}
