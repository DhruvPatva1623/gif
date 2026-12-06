package demo

import "testing"

func TestCube(t *testing.T) {
	if got := Cube(3); got != 27 {
		t.Fatalf("Cube(3) = %d, want 27", got)
	}
	if got := Cube(-2); got != -8 {
		t.Fatalf("Cube(-2) = %d, want -8", got)
	}
}
