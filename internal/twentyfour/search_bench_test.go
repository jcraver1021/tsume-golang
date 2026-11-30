package twentyfour_test

import (
	"testing"

	. "tsumegolang/internal/twentyfour"
)

// BenchmarkSearchHands keeps the cost of overlapping ranges checkable.
// For example, each slot covering 1-3 is 81 hands but only 15 distinct multisets,
// so the search should pay for 15 solves rather than 81; solving every hand on
// its own takes roughly five times as long.
func BenchmarkSearchHands(b *testing.B) {
	cards := NewCardRange(1, 3)
	params := NewSearchParams(cards, cards, cards, cards)

	b.ReportAllocs()

	for b.Loop() {
		SearchHands(params)
	}
}
