package shop

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]Order{{1, "Ada", 1250}, {2, "Bo", -250}}); got != 1000 {
		t.Fatalf("got %d", got)
	}
}
