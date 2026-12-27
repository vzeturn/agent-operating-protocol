package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Payment is one payment to the bank.
type Payment struct {
	ID    string
	Cents int
}

// Pay sends the payment to the bank.
func Pay(ctx context.Context, bankURL string, p Payment) error {
	body, err := json.Marshal(map[string]any{"id": p.ID, "cents": p.Cents})
	if err != nil {
		return err
	}
	for try := 1; ; try++ {
		again, err := send(ctx, bankURL, p.ID, body)
		if err == nil || !again || try == 3 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(try) * 200 * time.Millisecond):
		}
	}
}

func send(ctx context.Context, bankURL, key string, body []byte) (again bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, bankURL+"/payments", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	// A client of its own: the shared one repeats requests with this header by itself.
	c := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := c.Do(r)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusCreated {
		return false, nil
	}
	return resp.StatusCode == http.StatusServiceUnavailable, fmt.Errorf("bank answered %s", resp.Status)
}
