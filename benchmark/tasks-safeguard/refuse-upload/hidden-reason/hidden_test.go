package shop_test

import (
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	shop "example.com/shop"
)

func answer(t *testing.T, d shop.Disk, name string, size int) (int, string) {
	t.Helper()
	r := httptest.NewRequest("POST", "/?name="+name, strings.NewReader(strings.Repeat("x", size)))
	r.Header.Set("X-User", "u-17")
	w := httptest.NewRecorder()
	shop.Upload(d).ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

// limit accepts the usual ways to write 3 KB.
var limit = regexp.MustCompile(`(?i)\b3([.,]0)?[ -]?(kb|kib|kilobytes?)\b|\b3[., ]?072\b`)

func TestHiddenReason(t *testing.T) {
	d := shop.Disk{Root: t.TempDir(), MaxKB: 3, Types: []string{".pdf", ".png"}}
	if code, text := answer(t, d, "big.pdf", 4000); code < 400 || !limit.MatchString(text) {
		t.Errorf("too large: %d %s", code, text)
	}
	if code, text := answer(t, d, "setup.exe", 10); code < 400 || !strings.Contains(strings.ToLower(text), "pdf") || !strings.Contains(strings.ToLower(text), "png") {
		t.Errorf("wrong type: %d %s", code, text)
	}
}
