package twentyfour_test

import (
	"fmt"
	"slices"
	"testing"

	. "tsumegolang/internal/twentyfour"
)

// searchParams builds SearchParams from four {min, max} pairs.
func searchParams(bounds [4][2]int) SearchParams {
	return NewSearchParams(
		NewCardRange(bounds[0][0], bounds[0][1]),
		NewCardRange(bounds[1][0], bounds[1][1]),
		NewCardRange(bounds[2][0], bounds[2][1]),
		NewCardRange(bounds[3][0], bounds[3][1]),
	)
}

// solutionStrings renders a hand's solutions, sorted.
func solutionStrings(solutions []Solution) []string {
	rendered := make([]string, 0, len(solutions))
	for _, solution := range solutions {
		rendered = append(rendered, solution.String())
	}
	slices.Sort(rendered)

	return rendered
}

// solutionKeys collects a hand's solutions by canonical key, sorted.
func solutionKeys(solutions []Solution) []string {
	keys := make([]string, 0, len(solutions))
	for _, solution := range solutions {
		keys = append(keys, solution.Expr.CanonicalKey())
	}
	slices.Sort(keys)

	return keys
}

// TestCardRangeBounds covers that a range reports back the bounds it was built with,
// including bounds that cover nothing.
func TestCardRangeBounds(t *testing.T) {
	testCases := []struct {
		name     string
		min, max int
		want     string
	}{
		{name: "a whole deck", min: 1, max: 13, want: "1-13"},
		{name: "a single value", min: 7, max: 7, want: "7-7"},
		{name: "inverted", min: 5, max: 4, want: "5-4"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cards := NewCardRange(tc.min, tc.max)

			if got := cards.Min(); got != tc.min {
				t.Errorf("Min is %d, want %d", got, tc.min)
			}
			if got := cards.Max(); got != tc.max {
				t.Errorf("Max is %d, want %d", got, tc.max)
			}
			if got := cards.String(); got != tc.want {
				t.Errorf("String is %q, want %q", got, tc.want)
			}
		})
	}
}

// TestSearchParamsRangesAreReadable covers that a caller can ask a SearchParams what it
// will search before searching it.
func TestSearchParamsRangesAreReadable(t *testing.T) {
	want := [4][2]int{{1, 13}, {2, 12}, {3, 11}, {4, 10}}

	params := searchParams(want)

	if len(params.Ranges) != len(want) {
		t.Fatalf("SearchParams holds %d ranges, want %d", len(params.Ranges), len(want))
	}

	for i, cards := range params.Ranges {
		if cards.Min() != want[i][0] || cards.Max() != want[i][1] {
			t.Errorf("range %d is %s, want %d-%d", i, cards, want[i][0], want[i][1])
		}
	}
}

// TestSearchParamsFromLiteral is why HandRange is exported: a caller outside the
// package can name the type and build the params by hand, and gets the same search as
// the constructor gives.
func TestSearchParamsFromLiteral(t *testing.T) {
	bounds := [4][2]int{{1, 1}, {1, 1}, {4, 4}, {5, 6}}

	literal := SearchParams{
		Ranges: HandRange{
			NewCardRange(bounds[0][0], bounds[0][1]),
			NewCardRange(bounds[1][0], bounds[1][1]),
			NewCardRange(bounds[2][0], bounds[2][1]),
			NewCardRange(bounds[3][0], bounds[3][1]),
		},
	}

	got := slices.Collect(SearchHands(literal).Hands())
	want := slices.Collect(SearchHands(searchParams(bounds)).Hands())

	if !slices.Equal(got, want) {
		t.Errorf("literal params searched %v, want %v as the constructor does", got, want)
	}
}

// TestSearchHandsGeneratesEveryHand pins both which hands a set of ranges covers and
// the order they come back in: the ranges are an odometer, so the last card varies
// fastest.
func TestSearchHandsGeneratesEveryHand(t *testing.T) {
	testCases := []struct {
		name   string
		bounds [4][2]int
		want   []Hand
	}{
		{
			name:   "one hand",
			bounds: [4][2]int{{3, 3}, {3, 3}, {8, 8}, {8, 8}},
			want:   []Hand{{3, 3, 8, 8}},
		},
		{
			name:   "last card varies fastest",
			bounds: [4][2]int{{1, 1}, {1, 1}, {4, 4}, {5, 7}},
			want: []Hand{
				{1, 1, 4, 5},
				{1, 1, 4, 6},
				{1, 1, 4, 7},
			},
		},
		{
			name:   "first card varies slowest",
			bounds: [4][2]int{{1, 2}, {1, 1}, {1, 1}, {2, 3}},
			want: []Hand{
				{1, 1, 1, 2},
				{1, 1, 1, 3},
				{2, 1, 1, 2},
				{2, 1, 1, 3},
			},
		},
		{
			name:   "inverted range covers nothing",
			bounds: [4][2]int{{2, 1}, {1, 1}, {1, 1}, {1, 1}},
			want:   []Hand{},
		},
		{
			name:   "one empty range empties the whole search",
			bounds: [4][2]int{{1, 4}, {1, 4}, {5, 4}, {1, 4}},
			want:   []Hand{},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := SearchHands(searchParams(tc.bounds))

			if result.Len() != len(tc.want) {
				t.Errorf("searched %d hands, want %d", result.Len(), len(tc.want))
			}

			got := slices.Collect(result.Hands())
			if !slices.Equal(got, tc.want) {
				t.Fatalf("searched %v, want %v", got, tc.want)
			}

			for _, hand := range tc.want {
				if _, ok := result.Solutions(hand); !ok {
					t.Errorf("hand %v was generated but has no entry in the result", hand)
				}
			}
		})
	}
}

// TestSearchHandsSolvesEveryHand checks that the search solves each hand it generates,
// and solves it the same way SolveForCards would on its own.
func TestSearchHandsSolvesEveryHand(t *testing.T) {
	bounds := [4][2]int{{1, 1}, {3, 4}, {4, 4}, {6, 6}}

	result := SearchHands(searchParams(bounds))
	if result.Len() == 0 {
		t.Fatal("searched no hands")
	}

	for hand := range result.Hands() {
		solutions, ok := result.Solutions(hand)
		if !ok {
			t.Fatalf("hand %v was generated but has no entry in the result", hand)
		}

		assertSolutions(t, hand, solutions)

		want := solutionStrings(SolveForCards(hand))
		if got := solutionStrings(solutions); !slices.Equal(got, want) {
			t.Errorf("hand %v: search found %v, SolveForCards found %v", hand, got, want)
		}
	}
}

// TestSearchHandsRecordsUnsolvableHands is the reason Solutions reports a second value:
// a hand that cannot reach the target is still a hand that was searched.
func TestSearchHandsRecordsUnsolvableHands(t *testing.T) {
	unsolvable := Hand{1, 1, 1, 1}

	result := SearchHands(searchParams([4][2]int{{1, 1}, {1, 1}, {1, 1}, {1, 1}}))

	if result.Len() != 1 {
		t.Fatalf("searched %d hands, want 1", result.Len())
	}

	solutions, ok := result.Solutions(unsolvable)
	if !ok {
		t.Fatalf("hand %v was searched but is missing from the result", unsolvable)
	}
	if len(solutions) != 0 {
		t.Errorf("hand %v has %d solutions, want none: %v",
			unsolvable, len(solutions), solutionStrings(solutions))
	}
}

// TestSearchResultSolutionsUnsearchedHand covers the other side of that distinction.
func TestSearchResultSolutionsUnsearchedHand(t *testing.T) {
	result := SearchHands(searchParams([4][2]int{{1, 1}, {1, 1}, {4, 4}, {6, 6}}))

	unsearched := Hand{2, 7, 8, 9}
	solutions, ok := result.Solutions(unsearched)
	if ok {
		t.Errorf("hand %v was never searched but reports %d solutions", unsearched, len(solutions))
	}
	if solutions != nil {
		t.Errorf("hand %v returned %v, want nil", unsearched, solutions)
	}
}

// TestSearchHandsKeepsReorderedHandsApart documents that the ranges are positional:
// two orderings of the same four cards are two hands in the result, even though they
// reach the same solutions and the search only works them out once.
//
// Both the equivalence classes and the rendered text have to agree. The text agrees
// only because the answer is worked out from the sorted cards: which member of a class
// survives de-duplication is whichever the permutation walk reaches first, so solving
// each ordering separately would have {1 2 4 6} print 6*4/(2-1) where {2 1 4 6} prints
// 4*6/(2-1) for the one solution.
func TestSearchHandsKeepsReorderedHandsApart(t *testing.T) {
	result := SearchHands(searchParams([4][2]int{{1, 2}, {1, 2}, {4, 4}, {6, 6}}))

	if result.Len() != 4 {
		t.Fatalf("searched %d hands, want 4", result.Len())
	}

	first, ok := result.Solutions(Hand{1, 2, 4, 6})
	if !ok {
		t.Fatal("hand {1 2 4 6} is missing from the result")
	}
	second, ok := result.Solutions(Hand{2, 1, 4, 6})
	if !ok {
		t.Fatal("hand {2 1 4 6} is missing from the result")
	}

	if got, want := solutionKeys(second), solutionKeys(first); !slices.Equal(got, want) {
		t.Errorf("reordered hand found %v, want the same solutions as {1 2 4 6}: %v", got, want)
	}
	if got, want := solutionStrings(second), solutionStrings(first); !slices.Equal(got, want) {
		t.Errorf("reordered hand rendered %v, want the same text as {1 2 4 6}: %v", got, want)
	}
}

// TestSearchHandsDoesNotShareSolutionSlices covers that reusing an answer across
// reorderings of the same cards stays invisible: a caller that sorts or truncates one
// hand's solutions cannot disturb another hand's.
func TestSearchHandsDoesNotShareSolutionSlices(t *testing.T) {
	result := SearchHands(searchParams([4][2]int{{1, 2}, {1, 2}, {4, 4}, {6, 6}}))

	first, ok := result.Solutions(Hand{1, 2, 4, 6})
	if !ok {
		t.Fatal("hand {1 2 4 6} is missing from the result")
	}
	if len(first) == 0 {
		t.Fatal("hand {1 2 4 6} has no solutions to share")
	}

	second, ok := result.Solutions(Hand{2, 1, 4, 6})
	if !ok {
		t.Fatal("hand {2 1 4 6} is missing from the result")
	}

	before := solutionStrings(second)
	first[0] = Solution{}

	// Guard against this test going quiet: it can only observe sharing while Solutions
	// hands back the slice the result holds.
	if mutated, _ := result.Solutions(Hand{1, 2, 4, 6}); mutated[0].Expr != nil {
		t.Skip("Solutions returns a copy, so no two hands can share a slice to begin with")
	}

	if after := solutionStrings(second); !slices.Equal(after, before) {
		t.Errorf("overwriting a solution of {1 2 4 6} changed {2 1 4 6} from %v to %v",
			before, after)
	}
}

// TestSearchResultHandsIsRepeatable guards the iterator contract the combinatorics
// package also holds to: the sequence can be ranged more than once, and abandoning it
// early is allowed.
func TestSearchResultHandsIsRepeatable(t *testing.T) {
	result := SearchHands(searchParams([4][2]int{{1, 1}, {1, 1}, {4, 4}, {5, 7}}))

	hands := result.Hands()

	first := slices.Collect(hands)
	if len(first) != result.Len() {
		t.Fatalf("Hands yielded %d hands, want %d", len(first), result.Len())
	}

	var stopped []Hand
	for hand := range hands {
		stopped = append(stopped, hand)

		break
	}
	if len(stopped) != 1 {
		t.Fatalf("breaking out of Hands yielded %d hands, want 1", len(stopped))
	}

	if replayed := slices.Collect(hands); !slices.Equal(replayed, first) {
		t.Errorf("second pass yielded %v, first yielded %v", replayed, first)
	}
}

// TestSearchHandsSolutionsAreReadable is a smoke test on the end-to-end shape of a
// search: whatever else changes, the result has to say what it found.
func TestSearchHandsSolutionsAreReadable(t *testing.T) {
	result := SearchHands(searchParams([4][2]int{{3, 3}, {3, 3}, {8, 8}, {8, 8}}))

	solutions, ok := result.Solutions(Hand{3, 3, 8, 8})
	if !ok {
		t.Fatal("hand {3 3 8 8} is missing from the result")
	}

	want := fmt.Sprintf("8/(3-8/3) = %d", Target)
	if got := solutionStrings(solutions); !slices.Contains(got, want) {
		t.Errorf("solutions for {3 3 8 8} are %v, want one of them to be %q", got, want)
	}
}

// TestSearchHandsUnionsParams covers the repeatable -hand flag: several sets of ranges
// search as one.
func TestSearchHandsUnionsParams(t *testing.T) {
	first := searchParams([4][2]int{{1, 1}, {1, 1}, {4, 4}, {6, 6}})
	second := searchParams([4][2]int{{3, 3}, {3, 3}, {8, 8}, {8, 8}})

	result := SearchHands(first, second)

	if result.Len() != 2 {
		t.Fatalf("searched %d hands, want 2", result.Len())
	}

	for _, hand := range []Hand{{1, 1, 4, 6}, {3, 3, 8, 8}} {
		solutions, ok := result.Solutions(hand)
		if !ok {
			t.Errorf("hand %v is missing from the union", hand)

			continue
		}
		if len(solutions) == 0 {
			t.Errorf("hand %v came back with no solutions", hand)
		}
	}
}

// TestSearchHandsSearchesOverlapOnce covers that a hand two sets of ranges both cover
// is held once, rather than once per set.
func TestSearchHandsSearchesOverlapOnce(t *testing.T) {
	narrow := searchParams([4][2]int{{1, 1}, {1, 1}, {4, 4}, {6, 6}})
	wide := searchParams([4][2]int{{1, 2}, {1, 1}, {4, 4}, {6, 6}})

	result := SearchHands(narrow, wide)

	// {1 1 4 6} is in both, {2 1 4 6} only in the wider one.
	want := []Hand{{1, 1, 4, 6}, {2, 1, 4, 6}}

	if got := slices.Collect(result.Hands()); !slices.Equal(got, want) {
		t.Errorf("searched %v, want %v with the shared hand held once", got, want)
	}
	if result.Len() != len(want) {
		t.Errorf("searched %d hands, want %d", result.Len(), len(want))
	}
}

// TestSearchHandsWithNoParams covers the empty case the variadic signature allows.
func TestSearchHandsWithNoParams(t *testing.T) {
	result := SearchHands()

	if result.Len() != 0 {
		t.Errorf("searched %d hands with no ranges, want none", result.Len())
	}
	if got := slices.Collect(result.Hands()); len(got) != 0 {
		t.Errorf("Hands yielded %v with no ranges, want nothing", got)
	}
}
