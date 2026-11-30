package combinatorics_test

import (
	"fmt"
	"slices"
	"testing"

	. "tsumegolang/pkg/algo/slice/combinatorics"
)

func TestPermutations(t *testing.T) {
	testCases := []struct {
		name     string
		input    []int
		expected [][]int
	}{
		{
			name:  "empty input",
			input: []int{},
			expected: [][]int{
				{}, // 0! == 1: the empty permutation
			},
		},
		{
			name:  "1 int",
			input: []int{1},
			expected: [][]int{
				{1},
			},
		},
		{
			name:  "3 ints",
			input: []int{1, 2, 3},
			expected: [][]int{
				{1, 2, 3},
				{2, 1, 3},
				{3, 1, 2},
				{1, 3, 2},
				{2, 3, 1},
				{3, 2, 1},
			},
		},
		{
			name:  "5 ints",
			input: []int{1, 2, 3, 4, 5},
			expected: [][]int{
				{1, 2, 3, 4, 5}, {2, 1, 3, 4, 5}, {3, 1, 2, 4, 5}, {1, 3, 2, 4, 5}, {2, 3, 1, 4, 5}, {3, 2, 1, 4, 5},
				{4, 2, 1, 3, 5}, {2, 4, 1, 3, 5}, {1, 4, 2, 3, 5}, {4, 1, 2, 3, 5}, {2, 1, 4, 3, 5}, {1, 2, 4, 3, 5},
				{1, 3, 4, 2, 5}, {3, 1, 4, 2, 5}, {4, 1, 3, 2, 5}, {1, 4, 3, 2, 5}, {3, 4, 1, 2, 5}, {4, 3, 1, 2, 5},
				{4, 3, 2, 1, 5}, {3, 4, 2, 1, 5}, {2, 4, 3, 1, 5}, {4, 2, 3, 1, 5}, {3, 2, 4, 1, 5}, {2, 3, 4, 1, 5},
				{5, 3, 4, 1, 2}, {3, 5, 4, 1, 2}, {4, 5, 3, 1, 2}, {5, 4, 3, 1, 2}, {3, 4, 5, 1, 2}, {4, 3, 5, 1, 2},
				{1, 3, 5, 4, 2}, {3, 1, 5, 4, 2}, {5, 1, 3, 4, 2}, {1, 5, 3, 4, 2}, {3, 5, 1, 4, 2}, {5, 3, 1, 4, 2},
				{5, 4, 1, 3, 2}, {4, 5, 1, 3, 2}, {1, 5, 4, 3, 2}, {5, 1, 4, 3, 2}, {4, 1, 5, 3, 2}, {1, 4, 5, 3, 2},
				{1, 4, 3, 5, 2}, {4, 1, 3, 5, 2}, {3, 1, 4, 5, 2}, {1, 3, 4, 5, 2}, {4, 3, 1, 5, 2}, {3, 4, 1, 5, 2},
				{2, 4, 1, 5, 3}, {4, 2, 1, 5, 3}, {1, 2, 4, 5, 3}, {2, 1, 4, 5, 3}, {4, 1, 2, 5, 3}, {1, 4, 2, 5, 3},
				{5, 4, 2, 1, 3}, {4, 5, 2, 1, 3}, {2, 5, 4, 1, 3}, {5, 2, 4, 1, 3}, {4, 2, 5, 1, 3}, {2, 4, 5, 1, 3},
				{2, 1, 5, 4, 3}, {1, 2, 5, 4, 3}, {5, 2, 1, 4, 3}, {2, 5, 1, 4, 3}, {1, 5, 2, 4, 3}, {5, 1, 2, 4, 3},
				{5, 1, 4, 2, 3}, {1, 5, 4, 2, 3}, {4, 5, 1, 2, 3}, {5, 4, 1, 2, 3}, {1, 4, 5, 2, 3}, {4, 1, 5, 2, 3},
				{3, 1, 5, 2, 4}, {1, 3, 5, 2, 4}, {5, 3, 1, 2, 4}, {3, 5, 1, 2, 4}, {1, 5, 3, 2, 4}, {5, 1, 3, 2, 4},
				{2, 1, 3, 5, 4}, {1, 2, 3, 5, 4}, {3, 2, 1, 5, 4}, {2, 3, 1, 5, 4}, {1, 3, 2, 5, 4}, {3, 1, 2, 5, 4},
				{3, 5, 2, 1, 4}, {5, 3, 2, 1, 4}, {2, 3, 5, 1, 4}, {3, 2, 5, 1, 4}, {5, 2, 3, 1, 4}, {2, 5, 3, 1, 4},
				{2, 5, 1, 3, 4}, {5, 2, 1, 3, 4}, {1, 2, 5, 3, 4}, {2, 1, 5, 3, 4}, {5, 1, 2, 3, 4}, {1, 5, 2, 3, 4},
				{4, 5, 2, 3, 1}, {5, 4, 2, 3, 1}, {2, 4, 5, 3, 1}, {4, 2, 5, 3, 1}, {5, 2, 4, 3, 1}, {2, 5, 4, 3, 1},
				{3, 5, 4, 2, 1}, {5, 3, 4, 2, 1}, {4, 3, 5, 2, 1}, {3, 4, 5, 2, 1}, {5, 4, 3, 2, 1}, {4, 5, 3, 2, 1},
				{4, 2, 3, 5, 1}, {2, 4, 3, 5, 1}, {3, 4, 2, 5, 1}, {4, 3, 2, 5, 1}, {2, 3, 4, 5, 1}, {3, 2, 4, 5, 1},
				{3, 2, 5, 4, 1}, {2, 3, 5, 4, 1}, {5, 3, 2, 4, 1}, {3, 5, 2, 4, 1}, {2, 5, 3, 4, 1}, {5, 2, 3, 4, 1},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var got [][]int
			for slice := range Permutations(tc.input) {
				got = append(got, append([]int(nil), slice...))
			}

			if len(got) != len(tc.expected) {
				t.Fatalf("expected %v permutations, got %v", len(tc.expected), len(got))
			}

			for i := range got {
				if !slices.Equal(got[i], tc.expected[i]) {
					t.Errorf("permutation %d: expected %v, got %v", i, tc.expected[i], got[i])
				}
			}
		})
	}
}

func TestPermutationsReuse(t *testing.T) {
	input := []int{1, 2, 3, 4}
	pristine := slices.Clone(input)

	seq := Permutations(input)

	// First pass
	var retained [][]int
	for permutation := range seq {
		retained = append(retained, permutation)
	}

	distinct := make(map[string]bool, len(retained))
	for _, permutation := range retained {
		distinct[fmt.Sprint(permutation)] = true
	}
	if len(distinct) != len(retained) {
		t.Errorf("retained %d permutations but only %d distinct values", len(retained), len(distinct))
	}

	// Second pass should produce the same permutations as the first pass.
	var replayed [][]int
	for permutation := range seq {
		replayed = append(replayed, slices.Clone(permutation))
	}

	if len(retained) != len(replayed) {
		t.Fatalf("first pass yielded %d permutations, second yielded %d", len(retained), len(replayed))
	}
	for i := range retained {
		if !slices.Equal(retained[i], replayed[i]) {
			t.Errorf("permutation %d: first pass %v, second pass %v", i, retained[i], replayed[i])
		}
	}

	if !slices.Equal(input, pristine) {
		t.Errorf("input mutated: got %v, want %v", input, pristine)
	}
}
