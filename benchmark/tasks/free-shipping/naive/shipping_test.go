package shop

import "testing"

func TestShipping(t *testing.T) {
	if Shipping(5001) != 0 {
		t.Error("large orders ship free")
	}
}
