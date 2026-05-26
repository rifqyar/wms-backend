package usecase

import "testing"

func TestABCFrequencyDays(t *testing.T) {
	cases := map[string]int{"A": 30, "B": 90, "C": 180, "": 0}
	for class, expected := range cases {
		if actual := abcFrequencyDays(class); actual != expected {
			t.Fatalf("abcFrequencyDays(%q) = %d, want %d", class, actual, expected)
		}
	}
}
