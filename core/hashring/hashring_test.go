package hashring

import (
	"slices"
	"testing"
)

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

func TestAddNode(t *testing.T) {
	var r Ring
	for _, name := range []string{"C", "A", "B"} {
		if err := r.AddNode(name); err != nil {
			t.Fatalf("AddNode(%q) = %v, want nil", name, err)
		}
	}

	var got []string
	for _, n := range r.nodes {
		got = append(got, n.name)
	}
	want := []string{"A", "C", "B"}
	res := slices.Equal(want, got)
	if !res {
		t.Errorf("after adding C, A, B: node order = %q, want %q", got, want)
	}
}

func TestAddNodeError(t *testing.T) {
	tests := []struct {
		name   string
		first  string
		second string
	}{
		{"duplicate name", "A", "A"},
		{"position collision", "node-31705", "node-40730"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r Ring
			if err := r.AddNode(tt.first); err != nil {
				t.Fatalf("AddNode(%q) = %v, want nil", tt.first, err)
			}
			if err := r.AddNode(tt.second); err == nil {
				t.Errorf("after AddNode(%q), AddNode(%q) = nil, want error", tt.first, tt.second)
			}
			if got := len(r.nodes); got != 1 {
				t.Errorf("len(r.nodes) = %d, want 1", got)
			}
		})
	}
}
