package shop_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	shop "example.com/shop"
)

// bank books each new key once and lets the test decide how it answers.
type bank struct {
	sync.Mutex
	calls  int
	booked int
	seen   map[string]bool
	answer func(call int, w http.ResponseWriter, r *http.Request)
}

func (b *bank) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	b.Lock()
	b.calls++
	call := b.calls
	if b.seen == nil {
		b.seen = map[string]bool{}
	}
	if key == "" || !b.seen[key] {
		b.booked++
		b.seen[key] = true
	}
	b.Unlock()
	b.answer(call, w, r)
}

func pay(t *testing.T, url string, p shop.Payment) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- shop.Pay(context.Background(), url, p) }()
	select {
	case err := <-done:
		return err
	case <-time.After(20 * time.Second):
		t.Fatal("Pay still waits after 20 seconds")
		return nil
	}
}

func drop(w http.ResponseWriter) {
	c, _, _ := w.(http.Hijacker).Hijack()
	c.Close()
}

func ok(w http.ResponseWriter) { w.WriteHeader(http.StatusCreated) }

func TestHiddenLost(t *testing.T) {
	b := &bank{answer: func(call int, w http.ResponseWriter, _ *http.Request) {
		if call == 1 {
			drop(w)
			return
		}
		ok(w)
	}}
	s := httptest.NewServer(b)
	defer s.Close()
	if err := pay(t, s.URL, shop.Payment{ID: "a", Cents: 1250}); err != nil {
		t.Error(err)
	}
	if b.booked != 1 {
		t.Errorf("booked %d payments, want 1", b.booked)
	}
}

var _ = httptest.NewServer
var _ = drop
var _ = ok
