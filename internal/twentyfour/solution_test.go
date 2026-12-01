package twentyfour_test

import (
	"fmt"
	"testing"

	. "tsumegolang/internal/twentyfour"
	"tsumegolang/pkg/tool/rpn"
)

// assertSolutions checks the contract every returned Solution has to satisfy, whatever
// the hand: it reaches the target in exactly three operations, and its tree agrees
// with the value it reports.
func assertSolutions(t *testing.T, cards [4]int, solutions []Solution) {
	t.Helper()

	want := rpn.MustNewRational(Target, 1)
	for i, solution := range solutions {
		if !solution.Result.Value.Equal(want) {
			t.Errorf("SolveForCards(%v) solution %d is %s, want value %s",
				cards, i, solution, want)
		}

		// Four cards are combined by three operators.
		if got := len(solution.Result.IntermediateResults); got != 3 {
			t.Errorf("SolveForCards(%v) solution %d has %d intermediate results, want 3",
				cards, i, got)
			continue
		}

		last := solution.Result.IntermediateResults[2]
		if !last.Equal(solution.Result.Value) {
			t.Errorf("SolveForCards(%v) solution %d: last intermediate %s does not match value %s",
				cards, i, last, solution.Result.Value)
		}

		if solution.Expr == nil {
			t.Errorf("SolveForCards(%v) solution %d has no expression", cards, i)
		}
	}
}

func TestSolveForCards(t *testing.T) {
	testCases := []struct {
		name         string
		cards        [4]int
		wantSolvable bool
	}{
		// Solvable with a whole number at every step. 4 4 10 10 and 5 5 5 5 divide,
		// but only ever exactly: (10*10-4)/4 and 5*5-5/5.
		{name: "1 1 4 6", cards: [4]int{1, 1, 4, 6}, wantSolvable: true},
		{name: "1 2 3 4", cards: [4]int{1, 2, 3, 4}, wantSolvable: true},
		{name: "2 7 8 9", cards: [4]int{2, 7, 8, 9}, wantSolvable: true},
		{name: "3 3 3 3", cards: [4]int{3, 3, 3, 3}, wantSolvable: true},
		{name: "6 6 6 6", cards: [4]int{6, 6, 6, 6}, wantSolvable: true},
		{name: "4 4 10 10", cards: [4]int{4, 4, 10, 10}, wantSolvable: true},
		{name: "5 5 5 5", cards: [4]int{5, 5, 5, 5}, wantSolvable: true},

		// Solvable, but every solution passes through a fraction. These are the
		// hands integer division would miss entirely.
		{name: "3 3 8 8 needs fractions", cards: [4]int{3, 3, 8, 8}, wantSolvable: true},
		{name: "1 3 4 6 needs fractions", cards: [4]int{1, 3, 4, 6}, wantSolvable: true},
		{name: "1 5 5 5 needs fractions", cards: [4]int{1, 5, 5, 5}, wantSolvable: true},
		{name: "2 5 5 10 needs fractions", cards: [4]int{2, 5, 5, 10}, wantSolvable: true},
		{name: "1 4 5 6 needs fractions", cards: [4]int{1, 4, 5, 6}, wantSolvable: true},
		{name: "3 3 7 7 needs fractions", cards: [4]int{3, 3, 7, 7}, wantSolvable: true},

		// No arrangement reaches 24.
		{name: "1 1 1 1", cards: [4]int{1, 1, 1, 1}, wantSolvable: false},
		{name: "1 1 1 2", cards: [4]int{1, 1, 1, 2}, wantSolvable: false},
		{name: "1 1 1 3", cards: [4]int{1, 1, 1, 3}, wantSolvable: false},
		{name: "1 1 2 2", cards: [4]int{1, 1, 2, 2}, wantSolvable: false},
		{name: "1 1 3 3", cards: [4]int{1, 1, 3, 3}, wantSolvable: false},
		{name: "2 2 2 2", cards: [4]int{2, 2, 2, 2}, wantSolvable: false},
		{name: "9 9 9 9", cards: [4]int{9, 9, 9, 9}, wantSolvable: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			solutions := SolveForCards(tc.cards)

			if gotSolvable := len(solutions) > 0; gotSolvable != tc.wantSolvable {
				t.Fatalf("SolveForCards(%v) found %d solutions, want solvable = %v",
					tc.cards, len(solutions), tc.wantSolvable)
			}

			assertSolutions(t, tc.cards, solutions)
		})
	}
}

// TestSolveForCardsReturnsDistinctSolutions covers that equivalent expressions are
// collapsed: the search enumerates one candidate per (ordering, operators, pattern)
// triple, and many triples describe the same expression.
func TestSolveForCardsReturnsDistinctSolutions(t *testing.T) {
	hands := [][4]int{
		{1, 1, 4, 6},
		{1, 2, 3, 4},
		{3, 3, 3, 3},
		{6, 6, 6, 6},
		{3, 3, 8, 8},
		{2, 7, 8, 9},
	}

	for _, cards := range hands {
		t.Run(fmt.Sprint(cards), func(t *testing.T) {
			solutions := SolveForCards(cards)

			counts := make(map[string]int, len(solutions))
			for _, solution := range solutions {
				counts[solution.Expr.CanonicalKey()]++
			}

			if len(counts) == len(solutions) {
				return
			}

			worstKey, worstCount := "", 0
			for key, count := range counts {
				if count > worstCount {
					worstKey, worstCount = key, count
				}
			}

			t.Errorf("SolveForCards(%v) returned %d solutions but only %d are distinct; "+
				"%q appears %d times", cards, len(solutions), len(counts), worstKey, worstCount)
		})
	}
}

// TestSolveForCardsKeepsEveryDistinctSolution is the other half of de-duplication:
// collapsing duplicates must not lose solutions.
//
// The counts encode the equivalence CanonicalKey implements, so they move if that
// definition changes. They are here to catch over-collapsing, which distinctness alone
// cannot: returning only the first solution would satisfy that test and fail this one.
//
// What remains distinct under that equivalence is a difference in shape rather than in
// bookkeeping: 1 1 4 6 keeps 1*1*4*6 apart from 4/(1*1)*6, since one multiplies by the
// ones and the other divides by them. Collapsing those too would mean applying
// identities, which CanonicalKey deliberately does not.
func TestSolveForCardsKeepsEveryDistinctSolution(t *testing.T) {
	testCases := []struct {
		name  string
		cards [4]int
		want  int
	}{
		{name: "1 4 5 6", cards: [4]int{1, 4, 5, 6}, want: 2},
		{name: "1 3 4 6", cards: [4]int{1, 3, 4, 6}, want: 1},
		{name: "3 3 8 8", cards: [4]int{3, 3, 8, 8}, want: 1},
		{name: "3 3 3 3", cards: [4]int{3, 3, 3, 3}, want: 1},
		{name: "2 7 8 9", cards: [4]int{2, 7, 8, 9}, want: 1},
		{name: "6 6 6 6", cards: [4]int{6, 6, 6, 6}, want: 2},
		{name: "1 2 3 4", cards: [4]int{1, 2, 3, 4}, want: 4},
		{name: "1 1 4 6", cards: [4]int{1, 1, 4, 6}, want: 6},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			solutions := SolveForCards(tc.cards)
			if len(solutions) != tc.want {
				got := make([]string, 0, len(solutions))
				for _, solution := range solutions {
					got = append(got, solution.String())
				}

				t.Errorf("SolveForCards(%v) returned %d solutions, want %d: %v",
					tc.cards, len(solutions), tc.want, got)
			}
		})
	}
}

// TestSolveForCardsReportsReadableExpressions covers the other reason for the tree:
// a solution should say what it actually is.
func TestSolveForCardsReportsReadableExpressions(t *testing.T) {
	solutions := SolveForCards([4]int{3, 3, 8, 8})
	if len(solutions) != 1 {
		t.Fatalf("SolveForCards([3 3 8 8]) returned %d solutions, want 1", len(solutions))
	}

	if want := "8/(3-8/3) = 24"; solutions[0].String() != want {
		t.Errorf("solution = %q, want %q", solutions[0].String(), want)
	}
}

// TestSolveForCardsUsesFractionalIntermediates covers the reason the evaluator works
// in rationals: these hands are only solvable through a value that is not a whole
// number, so every solution must contain one.
func TestSolveForCardsUsesFractionalIntermediates(t *testing.T) {
	testCases := []struct {
		name  string
		cards [4]int
	}{
		{name: "3 3 8 8", cards: [4]int{3, 3, 8, 8}},
		{name: "1 3 4 6", cards: [4]int{1, 3, 4, 6}},
		{name: "1 5 5 5", cards: [4]int{1, 5, 5, 5}},
		{name: "2 5 5 10", cards: [4]int{2, 5, 5, 10}},
		{name: "1 4 5 6", cards: [4]int{1, 4, 5, 6}},
		{name: "3 3 7 7", cards: [4]int{3, 3, 7, 7}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			solutions := SolveForCards(tc.cards)
			if len(solutions) == 0 {
				t.Fatalf("SolveForCards(%v) found no solutions", tc.cards)
			}

			for i, solution := range solutions {
				fractional := false
				for _, intermediate := range solution.Result.IntermediateResults {
					rat, err := intermediate.Rational()
					if err != nil {
						t.Fatalf("solution %d: intermediate is not a rational: %v", i, err)
					}
					if !rat.IsInt() {
						fractional = true
						break
					}
				}

				if !fractional {
					t.Errorf("SolveForCards(%v) solution %s has no fractional intermediate, "+
						"but this hand is only solvable with one", tc.cards, solution)
				}
			}
		})
	}
}

// TestSolveForCardsIgnoresCardOrder covers that the search permutes its input, so the
// order the cards arrive in does not change what it finds.
func TestSolveForCardsIgnoresCardOrder(t *testing.T) {
	orderings := [][4]int{
		{1, 1, 4, 6},
		{6, 4, 1, 1},
		{4, 1, 6, 1},
		{1, 6, 1, 4},
	}

	want := len(SolveForCards(orderings[0]))
	if want == 0 {
		t.Fatalf("SolveForCards(%v) found no solutions", orderings[0])
	}

	for _, cards := range orderings[1:] {
		if got := len(SolveForCards(cards)); got != want {
			t.Errorf("SolveForCards(%v) found %d solutions, want %d as for %v",
				cards, got, want, orderings[0])
		}
	}
}

// TestSolveForCardsDoesNotMutateInput covers that a caller can reuse the hand it
// passed in. The parameter is an array, so this holds by value today; the test is
// here to catch a change to a slice parameter.
func TestSolveForCardsDoesNotMutateInput(t *testing.T) {
	cards := [4]int{1, 1, 4, 6}
	before := cards

	SolveForCards(cards)

	if cards != before {
		t.Errorf("cards = %v after SolveForCards, want %v", cards, before)
	}
}
