package usecase

import "testing"

// TestMulDivRound verifies the documented behavior and guards against regression.
func TestMulDivRound(t *testing.T) {
	got, err := mulDivRound(500000, 10000, 1945200)
	if err != nil {
		t.Fatal(err)
	}
	if got != 2570 {
		t.Fatalf("got %d want 2570", got)
	}
	amount, err := mulDivRound(1000, 1900000, 10000)
	if err != nil {
		t.Fatal(err)
	}
	if amount != 190000 {
		t.Fatalf("got %d want 190000", amount)
	}
}
