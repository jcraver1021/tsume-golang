package twentyfour_test

import (
	"testing"

	. "tsumegolang/internal/twentyfour"
)

// BenchmarkSolveForCards keeps the allocation count checkable. The search evaluates
// 24 orderings x 64 operator triples x 5 patterns, so allocations per operation show
// up multiplied by 7,680.
func BenchmarkSolveForCards(b *testing.B) {
	benchmarks := []struct {
		name  string
		cards [4]int
	}{
		{name: "solvable", cards: [4]int{1, 1, 4, 6}},
		{name: "unsolvable", cards: [4]int{1, 1, 1, 1}},
		{name: "fractions only", cards: [4]int{3, 3, 8, 8}},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				SolveForCards(bm.cards)
			}
		})
	}
}
