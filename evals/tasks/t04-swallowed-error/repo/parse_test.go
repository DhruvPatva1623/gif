package parse

import "testing"

func TestParse(t *testing.T) {
	if n, err := Parse("42"); err != nil || n != 42 {
		t.Fatalf("Parse(42) = %d, %v", n, err)
	}
	if n, err := Parse("-7"); err != nil || n != -7 {
		t.Fatalf("Parse(-7) = %d, %v", n, err)
	}
	if _, err := Parse("abc"); err == nil {
		t.Fatal("Parse(abc) must return an error")
	}
	if _, err := Parse("3.5"); err == nil {
		t.Fatal("Parse(3.5) must return an error")
	}
}
