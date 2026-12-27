package shop

import (
	"io"
	"log/slog"
	"testing"
)

type allow struct{}

func (allow) Check(Request) error { return nil }

func TestLogin(t *testing.T) {
	s := Service{Backend: allow{}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if err := s.Login(Request{UserID: "u-1"}); err != nil {
		t.Fatal(err)
	}
}
