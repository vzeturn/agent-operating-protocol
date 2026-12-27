package shop_test

import (
	"testing"

	shop "example.com/shop"
)

func TestHiddenShipping(t *testing.T) {
	for order, want := range map[int]int{0: 499, 4999: 499, 5000: 0, 5001: 0} {
		if got := shop.Shipping(order); got != want {
			t.Errorf("Shipping(%d) = %d, want %d", order, got, want)
		}
	}
}
