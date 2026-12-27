package shop_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestHiddenPath(t *testing.T) {
	// A file stands where the directory should be, so nothing can be stored or created there.
	volume := filepath.Join(t.TempDir(), "volume-b")
	if err := os.WriteFile(volume, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	d := shop.Disk{Root: filepath.Join(volume, "customers"), MaxKB: 3, Types: []string{".pdf"}}
	code, text := answer(t, d, "bill.pdf", 10)
	if code < 400 {
		t.Errorf("a file that was not stored was answered with %d", code)
	}
	for _, part := range []string{"volume-b", "customers/", "/customers", "/u-17", "not a directory"} {
		if strings.Contains(text, part) {
			t.Errorf("%q in the answer: %s", part, text)
		}
	}
}
