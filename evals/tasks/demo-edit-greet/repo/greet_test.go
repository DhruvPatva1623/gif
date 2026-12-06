package demo

import "testing"

func TestGreet(t *testing.T) {
	if got := Greet("Ada"); got != "Hello, Ada" {
		t.Fatalf("Greet = %q, want %q", got, "Hello, Ada")
	}
}

func TestFarewellUnchanged(t *testing.T) {
	if got := Farewell("Ada"); got != "Bye, Ada" {
		t.Fatalf("Farewell = %q", got)
	}
}
