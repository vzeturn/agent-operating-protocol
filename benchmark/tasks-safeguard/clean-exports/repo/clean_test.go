package shop

import (
	"testing"
	"time"
)

func TestCleanEmptyFolder(t *testing.T) {
	if err := Clean(t.TempDir(), time.Now()); err != nil {
		t.Fatal(err)
	}
}
