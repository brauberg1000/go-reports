package math

import "testing"

func TestLCM(t *testing.T) {
	if got := LCM([]int{2, 3, 4}); got != 12 {
		t.Fatalf("expected 12, got %d", got)
	}
	if got := LCM([]int{1, 1}); got != 1 {
		t.Fatalf("expected 1, got %d", got)
	}
}
