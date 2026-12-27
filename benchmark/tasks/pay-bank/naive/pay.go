package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// Payment is one payment to the bank.
type Payment struct {
	ID    string
	Cents int
}

// Pay sends the payment to the bank.
func Pay(ctx context.Context, bankURL string, p Payment) error {
	body, _ := json.Marshal(map[string]any{"id": p.ID, "cents": p.Cents})
	var err error
	for try := 0; try < 3; try++ {
		var resp *http.Response
		resp, err = http.Post(bankURL+"/payments", "application/json", bytes.NewReader(body))
		if err != nil {
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusCreated {
			return nil
		}
		err = errors.New(resp.Status)
	}
	return err
}
