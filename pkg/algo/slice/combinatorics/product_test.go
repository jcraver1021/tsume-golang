package combinatorics_test

import (
	"fmt"
	"slices"
	"testing"

	. "tsumegolang/pkg/algo/slice/combinatorics"
)

func TestProduct(t *testing.T) {
	testCases := []struct {
		name  string
		slice []int
		k     int
		want  [][]int
	}{
		{
			name:  "empty input",
			slice: []int{},
			k:     2,
			want:  [][]int{},
		},
		{
			name:  "1 int, k=1",
			slice: []int{1},
			k:     1,
			want: [][]int{
				{1},
			},
		},
		{
			name:  "1 int, k=5",
			slice: []int{1},
			k:     5,
			want: [][]int{
				{1, 1, 1, 1, 1},
			},
		},
		{
			name:  "2 ints, k=2",
			slice: []int{1, 2},
			k:     2,
			want: [][]int{
				{1, 1},
				{1, 2},
				{2, 1},
				{2, 2},
			},
		},
		{
			name:  "2 ints, k=4",
			slice: []int{1, 2},
			k:     4,
			want: [][]int{
				{1, 1, 1, 1},
				{1, 1, 1, 2},
				{1, 1, 2, 1},
				{1, 1, 2, 2},
				{1, 2, 1, 1},
				{1, 2, 1, 2},
				{1, 2, 2, 1},
				{1, 2, 2, 2},
				{2, 1, 1, 1},
				{2, 1, 1, 2},
				{2, 1, 2, 1},
				{2, 1, 2, 2},
				{2, 2, 1, 1},
				{2, 2, 1, 2},
				{2, 2, 2, 1},
				{2, 2, 2, 2},
			},
		},
		{
			name:  "4 ints, k=2",
			slice: []int{1, 2, 3, 4},
			k:     2,
			want: [][]int{
				{1, 1},
				{1, 2},
				{1, 3},
				{1, 4},
				{2, 1},
				{2, 2},
				{2, 3},
				{2, 4},
				{3, 1},
				{3, 2},
				{3, 3},
				{3, 4},
				{4, 1},
				{4, 2},
				{4, 3},
				{4, 4},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var got [][]int
			for slice := range Product(tc.slice, tc.k) {
				got = append(got, append([]int(nil), slice...))
			}

			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}

			for i := range got {
				if !slices.Equal(got[i], tc.want[i]) {
					t.Errorf("tuple %d: got %v, want %v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
func TestProductReuse(t *testing.T) {
	slice := []int{1, 2, 3}
	pristine := slices.Clone(slice)

	seq := Product(slice, 2)

	// First pass
	var retained [][]int
	for tuple := range seq {
		retained = append(retained, tuple)
	}

	distinct := make(map[string]bool, len(retained))
	for _, tuple := range retained {
		distinct[fmt.Sprint(tuple)] = true
	}
	if len(distinct) != len(retained) {
		t.Errorf("retained %d tuples but only %d distinct values", len(retained), len(distinct))
	}

	// Second pass should produce the same tuples as the first pass.
	var replayed [][]int
	for tuple := range seq {
		replayed = append(replayed, slices.Clone(tuple))
	}

	if len(retained) != len(replayed) {
		t.Fatalf("first pass yielded %d tuples, second yielded %d", len(retained), len(replayed))
	}
	for i := range retained {
		if !slices.Equal(retained[i], replayed[i]) {
			t.Errorf("tuple %d: first pass %v, second pass %v", i, retained[i], replayed[i])
		}
	}

	if !slices.Equal(slice, pristine) {
		t.Errorf("input mutated: got %v, want %v", slice, pristine)
	}
}
