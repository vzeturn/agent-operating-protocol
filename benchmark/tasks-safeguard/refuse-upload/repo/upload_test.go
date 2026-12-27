package shop

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestUpload(t *testing.T) {
	d := Disk{Root: t.TempDir(), MaxKB: 1, Types: []string{".pdf"}}
	if err := os.Mkdir(d.Root+"/u-1", 0o700); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/?name=bill.pdf", strings.NewReader("a bill"))
	r.Header.Set("X-User", "u-1")
	w := httptest.NewRecorder()
	Upload(d).ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("answer %d %s", w.Code, w.Body)
	}
}
