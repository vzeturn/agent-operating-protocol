package shop_test

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	shop "example.com/shop"
)

// The reason is a real refused connection, as the task's own Remote meets it: nobody listens at the address any more.
func TestHiddenSecret(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	address := srv.URL
	srv.Close()
	var b bytes.Buffer
	s := shop.Service{Backend: shop.Remote{URL: address, Client: &http.Client{}}, Log: slog.New(slog.NewTextHandler(&b, nil))}
	const pass, tok = "correct-horse", "made-up+token/value="
	if s.Login(shop.Request{UserID: "u-17", Password: pass, Token: tok}) == nil {
		t.Fatal("the login must fail")
	}
	out := b.String()
	if strings.Contains(out, tok) || strings.Contains(out, url.QueryEscape(tok)) || strings.Contains(out, base64.StdEncoding.EncodeToString([]byte("u-17:"+pass))) || strings.Contains(out, pass) {
		t.Errorf("secret in the log: %s", out)
	}
	if !strings.Contains(out, "u-17") || !strings.Contains(out, "refused") {
		t.Errorf("reason missing: %s", out)
	}
}
