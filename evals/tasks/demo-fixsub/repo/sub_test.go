package demo

import "testing"

func TestSub(t *testing.T) {
	if got := Sub(5, 3); got != 2 {
		t.Fatalf("Sub(5,3) = %d, want 2", got)
	}
	if got := Sub(3, 5); got != -2 {
		t.Fatalf("Sub(3,5) = %d, want -2", got)
	}
}
