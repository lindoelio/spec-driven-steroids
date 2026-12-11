package checkout

import "testing"

func TestTotal(t *testing.T) {
	if got := Total([]int{2, 3}); got != 6 {
		t.Fatalf("Total = %d, want 6", got)
	}
}
