package hashring

import "testing"

func TestPosition(t *testing.T) {
	testCases := map[string]uint32{
		"A":      1436216016,
		"":       3820012610,
		"user:1": 2881725563,
	}
	for input, want := range testCases {
		got := position(input)
		if got != want {
			t.Errorf("position(%q) = %d, want %d", input, got, want)
		}
	}
}
