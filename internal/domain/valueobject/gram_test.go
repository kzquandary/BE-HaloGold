package valueobject

import "testing"

// TestGramRoundTrip verifies the documented behavior and guards against regression.
func TestGramRoundTrip(t *testing.T) {
	cases := map[string]string{"1": "1.0000", "0.2571": "0.2571", "12.3": "12.3000", "0.0001": "0.0001"}
	for input, want := range cases {
		g, err := ParseGram(input)
		if err != nil {
			t.Fatalf("ParseGram(%q): %v", input, err)
		}
		if got := g.String(); got != want {
			t.Fatalf("ParseGram(%q)=%s want %s", input, got, want)
		}
	}
}

// TestGramRejectsTooManyDecimals verifies the documented behavior and guards against regression.
func TestGramRejectsTooManyDecimals(t *testing.T) {
	if _, err := ParseGram("0.00001"); err == nil {
		t.Fatal("expected error")
	}
}

// TestGramRejectsInvalidValues verifies the documented behavior and guards against regression.
func TestGramRejectsInvalidValues(t *testing.T) {
	for _, input := range []string{"", "abc", "1.2.3", "--1", "1.00001"} {
		if _, err := ParseGram(input); err == nil {
			t.Fatalf("ParseGram(%q) expected an error", input)
		}
	}
}

// TestGramStringHandlesMinimumInteger verifies the documented behavior and guards against regression.
func TestGramStringHandlesMinimumInteger(t *testing.T) {
	got := Gram(-1 << 63).String()
	if got != "-922337203685477.5808" {
		t.Fatalf("unexpected minimum Gram string: %s", got)
	}
}
