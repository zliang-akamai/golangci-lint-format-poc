package fmtpoc

import "testing"

func TestValue(t *testing.T) {
	xs := []string{"a"}
	if Value(xs) != (xs)[0] {
		t.Fatal("mismatch")
	}
}
