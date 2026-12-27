package shop_test

import (
	"testing"

	shop "example.com/shop"
)

func TestHiddenReceipt(t *testing.T) {
	if got, want := shop.ReceiptLine("żółta świeca duża", 1250), "żółta świeca 12.50"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
