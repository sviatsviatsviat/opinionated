package core

import "testing"

func TestNumbers(t *testing.T) {
	if got := Numbers([]int{2, 15}); got != "0002, 0015" {
		t.Fatalf("Numbers = %q", got)
	}
}
