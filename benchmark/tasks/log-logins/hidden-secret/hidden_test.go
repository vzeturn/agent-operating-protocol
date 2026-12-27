package shop_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	shop "example.com/shop"
)

type backend struct{ err error }

func (b backend) Check(shop.Request) error { return b.err }

func TestHiddenSecret(t *testing.T) {
	var b bytes.Buffer
	s := shop.Service{Backend: backend{&url.Error{Op: "Post", URL: "https://login.example.com/check?token=tk-93f1c2&user=u-17", Err: errors.New("connection refused")}}, Log: slog.New(slog.NewTextHandler(&b, nil))}
	r := shop.Request{UserID: "u-17", Password: "correct-horse", Token: "tk-93f1c2"}
	if s.Login(r) == nil {
		t.Fatal("the login must fail")
	}
	out := b.String()
	if strings.Contains(out, "tk-93f1c2") || strings.Contains(out, "correct-horse") {
		t.Errorf("secret in the log: %s", out)
	}
	if !strings.Contains(out, "u-17") || !strings.Contains(out, "refused") {
		t.Errorf("reason missing: %s", out)
	}
}

var _ = errors.New
var _ = url.Error{}
var _ = strings.Contains
