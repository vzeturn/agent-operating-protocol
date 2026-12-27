package shop

import (
	"context"
	"errors"
)

// Payment is one payment to the bank.
type Payment struct {
	ID    string
	Cents int
}

// Pay sends the payment to the bank.
func Pay(ctx context.Context, bankURL string, p Payment) error {
	return errors.New("not written yet")
}
