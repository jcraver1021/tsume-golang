package twentyfour

import (
	cmb "tsumegolang/pkg/algo/slice/combinatorics"
	"tsumegolang/pkg/tool/rpn"
)

// Solution is one way to reach the target, including the expression that does it and the result it produced.
type Solution struct {
	Expr   *rpn.Expr
	Result rpn.Result
}

func (s Solution) String() string {
	return s.Expr.String() + " = " + s.Result.Value.String()
}

type rpnHand [4]*rpn.Number

// fillRPNInput writes a pattern's steps into dst.
func fillRPNInput(dst []rpn.Step, cards rpnHand, ops Ops, pattern []rpn.StepType) {
	var c, o int

	for i, step := range pattern {
		switch step {
		case rpn.ValueStep:
			dst[i] = rpn.Step{Type: rpn.ValueStep, Value: cards[c]}
			c++
		case rpn.OpStep:
			dst[i] = rpn.Step{Type: rpn.OpStep, Op: ops[o]}
			o++
		}
	}
}

// SolveForCards returns every distinct way to reach Target using each card exactly once.
func SolveForCards(cards Hand) []Solution {
	solutions := []Solution{}
	target := rpn.MustNewRational(Target, 1)

	// Map each distinct card value to a Number to avoid repeated allocations.
	numbers := make(map[int]*rpn.Number, len(cards))
	for _, card := range cards {
		if _, ok := numbers[card]; !ok {
			numbers[card] = rpn.MustNewRational(card, 1)
		}
	}

	// Step buffer, sized to the longest pattern to avoid repeated allocations.
	longest := 0
	for _, pattern := range rpnPatterns {
		if len(pattern) > longest {
			longest = len(pattern)
		}
	}
	input := make([]rpn.Step, longest)
	seen := make(map[string]bool)

	for permutation := range cmb.Permutations(cards[:]) {
		ordered := rpnHand{
			numbers[permutation[0]],
			numbers[permutation[1]],
			numbers[permutation[2]],
			numbers[permutation[3]],
		}

		for ops := range cmb.Product(operators, 3) {
			for _, pattern := range rpnPatterns {
				fillRPNInput(input[:len(pattern)], ordered, Ops{ops[0], ops[1], ops[2]}, pattern)

				result, err := rpn.Eval(input[:len(pattern)])
				if err != nil {
					// We discard errors, since we are filtering for solutions that reach the target.
					continue
				}
				if !result.Value.Equal(target) {
					continue
				}

				// Only build expressions for candidates that already reach the target.
				expr, err := rpn.Parse(input[:len(pattern)])
				if err != nil {
					continue
				}

				// Only add solutions that have not been seen before.
				key := expr.CanonicalKey()
				if seen[key] {
					continue
				}
				seen[key] = true

				solutions = append(solutions, Solution{Expr: expr, Result: result})
			}
		}
	}

	return solutions
}
