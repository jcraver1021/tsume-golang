package twentyfour

import (
	"fmt"
	"iter"
	"slices"
)

// SearchResult holds the solutions found for every hand searched
type SearchResult struct {
	keys      []Hand
	solutions map[Hand][]Solution
}

// Len reports how many hands were searched, solvable or not.
func (r SearchResult) Len() int {
	return len(r.keys)
}

// Hands iterates the hands searched, in generation order.
func (r SearchResult) Hands() iter.Seq[Hand] {
	return slices.Values(r.keys)
}

// Solutions returns the solutions found for a hand, and whether the hand was searched
// at all. The two are worth telling apart: a searched hand with no way to reach the
// target and a hand outside the ranges both have zero solutions.
func (r SearchResult) Solutions(hand Hand) ([]Solution, bool) {
	solutions, ok := r.solutions[hand]

	return solutions, ok
}

// CardRange is an inclusive range of card values one slot of a hand may take.
type CardRange struct {
	min, max int
}

func NewCardRange(min, max int) CardRange {
	return CardRange{min: min, max: max}
}

// Min and Max report the bounds, so that a caller holding a CardRange can say what it
// asked for.
func (r CardRange) Min() int {
	return r.min
}

func (r CardRange) Max() int {
	return r.max
}

func (r CardRange) String() string {
	return fmt.Sprintf("%d-%d", r.min, r.max)
}

// HandRange is the range each of the four slots of a hand covers.
type HandRange [4]CardRange

type SearchParams struct {
	Ranges HandRange
}

func NewSearchParams(r0, r1, r2, r3 CardRange) SearchParams {
	return SearchParams{Ranges: HandRange{r0, r1, r2, r3}}
}

func (p SearchParams) generateHands() iter.Seq[Hand] {
	return func(yield func(Hand) bool) {
		for a := p.Ranges[0].min; a <= p.Ranges[0].max; a++ {
			for b := p.Ranges[1].min; b <= p.Ranges[1].max; b++ {
				for c := p.Ranges[2].min; c <= p.Ranges[2].max; c++ {
					for d := p.Ranges[3].min; d <= p.Ranges[3].max; d++ {
						if !yield(Hand{a, b, c, d}) {
							return
						}
					}
				}
			}
		}
	}
}

// SearchHands solves every hand the params cover. Several sets of ranges search as
// one: a hand covered by more than one of them is searched once.
//
// The ranges are positional, so overlapping ranges generate reorderings of the same
// cards over and over: 1-4 in all four slots is 256 hands but only 35 distinct
// multisets. SolveForCards ignores the order it is given the cards in, so each
// multiset is solved once and the answer reused for the rest.
func SearchHands(params ...SearchParams) SearchResult {
	result := SearchResult{
		keys:      []Hand{},
		solutions: make(map[Hand][]Solution),
	}

	solved := make(map[Hand][]Solution)

	for _, p := range params {
		for hand := range p.generateHands() {
			// Two sets of ranges can cover the same hand. The first one to reach it
			// wins, so that the result holds it once.
			if _, ok := result.solutions[hand]; ok {
				continue
			}

			// Sorting gives every reordering of the same cards one cache key.
			cards := hand
			slices.Sort(cards[:])

			solutions, ok := solved[cards]
			if !ok {
				solutions = SolveForCards(cards)
				solved[cards] = solutions
			}

			result.keys = append(result.keys, hand)
			// Each hand keeps its own slice, so that reusing an answer does not leave
			// reorderings of the same cards sharing one.
			result.solutions[hand] = slices.Clone(solutions)
		}
	}

	return result
}
