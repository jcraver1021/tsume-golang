package rpn_test

import (
	"errors"
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

// expr builds a step sequence from a compact spec: an int is a rational value step,
// an Op is an operator step.
func steps(spec ...any) []Step {
	out := make([]Step, 0, len(spec))
	for _, item := range spec {
		switch v := item.(type) {
		case int:
			out = append(out, Step{Type: ValueStep, Value: MustNewRational(v, 1)})
		case Op:
			out = append(out, MustNewOpStep(v))
		default:
			panic("unsupported spec item")
		}
	}

	return out
}

func TestParse(t *testing.T) {
	testCases := []struct {
		name    string
		steps   []Step
		want    string
		wantErr bool
	}{
		{name: "single value", steps: steps(7), want: "7"},
		{name: "addition", steps: steps(1, 2, Add), want: "1+2"},
		{name: "subtraction", steps: steps(5, 3, Sub), want: "5-3"},
		{name: "left associative product", steps: steps(6, 4, Mul, 1, Mul, 1, Mul), want: "6*4*1*1"},
		{name: "sum then product", steps: steps(1, 2, Add, 3, Mul), want: "(1+2)*3"},
		{name: "product then sum", steps: steps(1, 2, Mul, 3, Add), want: "1*2+3"},
		{name: "right operand of a subtraction", steps: steps(1, 2, 3, Sub, Sub), want: "1-(2-3)"},
		{name: "right operand of a division", steps: steps(8, 2, 4, Div, Div), want: "8/(2/4)"},
		{name: "nested division", steps: steps(8, 3, 8, 3, Div, Sub, Div), want: "8/(3-8/3)"},
		{name: "balanced", steps: steps(1, 2, Add, 3, 4, Add, Mul), want: "(1+2)*(3+4)"},

		{name: "no steps", steps: steps(), wantErr: true},
		{name: "operator with no operands", steps: steps(Add), wantErr: true},
		{name: "operator with one operand", steps: steps(1, Add), wantErr: true},
		{name: "leftover operands", steps: steps(1, 2), wantErr: true},
		{name: "nil value", steps: []Step{{Type: ValueStep}}, wantErr: true},
		{name: "invalid step type", steps: []Step{{Type: StepType(99)}}, wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.steps)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidExpression) {
					t.Errorf("error = %v, want one matching ErrInvalidExpression", err)
				}
				return
			}

			if got.String() != tc.want {
				t.Errorf("Parse().String() = %q, want %q", got.String(), tc.want)
			}
		})
	}
}

// TestParseAgreesWithEval covers that Parse accepts exactly the step sequences Eval
// accepts, so a caller cannot find itself with a value but no tree, or the reverse.
func TestParseAgreesWithEval(t *testing.T) {
	testCases := []struct {
		name  string
		steps []Step
	}{
		{name: "single value", steps: steps(7)},
		{name: "three operators", steps: steps(8, 3, 8, 3, Div, Sub, Div)},
		{name: "no steps", steps: steps()},
		{name: "operator with no operands", steps: steps(Add)},
		{name: "leftover operands", steps: steps(1, 2)},
		{name: "nil value", steps: []Step{{Type: ValueStep}}},
		{name: "invalid step type", steps: []Step{{Type: StepType(99)}}},
		{name: "division by zero", steps: steps(1, 0, Div)},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, evalErr := Eval(tc.steps)
			_, parseErr := Parse(tc.steps)

			// Division by zero is an arithmetic failure, not a malformed expression,
			// so Eval rejects it while Parse builds the tree happily.
			if errors.Is(evalErr, ErrDivideByZero) {
				if parseErr != nil {
					t.Errorf("Parse() error = %v, want nil for a well formed expression", parseErr)
				}
				return
			}

			if (evalErr != nil) != (parseErr != nil) {
				t.Errorf("Eval() error = %v but Parse() error = %v; they should agree",
					evalErr, parseErr)
			}
		})
	}
}

func TestCanonicalKey(t *testing.T) {
	t.Run("equivalent groupings share a key", func(t *testing.T) {
		groups := [][][]Step{
			{
				steps(6, 4, Mul, 1, Mul, 1, Mul), // ((6*4)*1)*1
				steps(6, 4, Mul, 1, 1, Mul, Mul), // (6*4)*(1*1)
				steps(6, 4, 1, 1, Mul, Mul, Mul), // 6*(4*(1*1))
				steps(1, 1, Mul, 4, Mul, 6, Mul), // ((1*1)*4)*6
			},
			{
				steps(1, 2, Add, 3, Add), // (1+2)+3
				steps(1, 2, 3, Add, Add), // 1+(2+3)
				steps(3, 2, Add, 1, Add), // (3+2)+1
			},
			{
				steps(1, 2, Add, 3, Sub), // (1+2)-3
				steps(1, 2, 3, Sub, Add), // 1+(2-3)
				steps(2, 3, Sub, 1, Add), // (2-3)+1
				steps(2, 1, Add, 3, Sub), // (2+1)-3
			},
			{
				steps(1, 1, Sub, 4, Add, 6, Mul), // (1-1+4)*6
				steps(1, 1, 4, Sub, Sub, 6, Mul), // (1-(1-4))*6
				steps(4, 1, Sub, 1, Add, 6, Mul), // (4-1+1)*6
				steps(4, 1, 1, Sub, Sub, 6, Mul), // (4-(1-1))*6
			},
			{
				steps(4, 6, Mul, 1, 1, Mul, Div), // 4*6/(1*1)
				steps(4, 6, Mul, 1, Div, 1, Div), // 4*6/1/1
				steps(4, 1, 1, Mul, Div, 6, Mul), // 4/(1*1)*6
				steps(6, 1, Div, 1, Div, 4, Mul), // 6/1/1*4
			},
		}

		for _, group := range groups {
			first, err := Parse(group[0])
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			for _, other := range group[1:] {
				got, err := Parse(other)
				if err != nil {
					t.Fatalf("Parse() error = %v", err)
				}
				if got.CanonicalKey() != first.CanonicalKey() {
					t.Errorf("%s keys as %s, but %s keys as %s; they are the same expression",
						got, got.CanonicalKey(), first, first.CanonicalKey())
				}
			}
		}
	})

	t.Run("different expressions keep different keys", func(t *testing.T) {
		pairs := [][2][]Step{
			{steps(1, 2, Sub), steps(2, 1, Sub)},                 // 1-2 vs 2-1
			{steps(8, 4, Div), steps(4, 8, Div)},                 // 8/4 vs 4/8
			{steps(1, 2, Add, 3, Mul), steps(1, 2, Mul, 3, Add)}, // (1+2)*3 vs 1*2+3
			{steps(8, 3, 8, 3, Div, Sub, Div), steps(8, 3, Mul)}, // 8/(3-8/3) vs 8*3
			{steps(1, 2, 3, Sub, Sub), steps(1, 2, Sub, 3, Sub)}, // 1-(2-3) vs (1-2)-3
			{steps(3, 2, Sub), steps(3, -2, Add)},                // 3-2 vs 3+(-2)
		}

		for _, pair := range pairs {
			a, err := Parse(pair[0])
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			b, err := Parse(pair[1])
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if a.CanonicalKey() == b.CanonicalKey() {
				t.Errorf("%s and %s both key as %s, but they are different expressions",
					a, b, a.CanonicalKey())
			}
		}
	})

	t.Run("runs normalise to one additive and one multiplicative list", func(t *testing.T) {
		testCases := []struct {
			name  string
			steps []Step
			want  string
		}{
			{
				name:  "a subtracted operand is marked, not reordered away",
				steps: steps(1, 2, Add, 3, Sub), // (1+2)-3
				want:  "(+ (- 3) 1 2)",
			},
			{
				name:  "dividing by a product divides by each of its factors",
				steps: steps(4, 6, Mul, 1, 1, Mul, Div), // 4*6/(1*1)
				want:  "(* (/ 1) (/ 1) 4 6)",
			},
			{
				name:  "a sum inside a product stays one operand of it",
				steps: steps(1, 2, Add, 3, Mul), // (1+2)*3
				want:  "(* (+ 1 2) 3)",
			},
			{
				name:  "a product inside a sum stays one operand of it",
				steps: steps(1, 2, Mul, 3, Add), // 1*2+3
				want:  "(+ (* 1 2) 3)",
			},
			{
				name:  "dividing by a quotient inverts only its left operand",
				steps: steps(8, 3, 8, 3, Div, Sub, Div), // 8/(3-8/3)
				want:  "(* (/ (+ (- (* (/ 3) 8)) 3)) 8)",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				tree, err := Parse(tc.steps)
				if err != nil {
					t.Fatalf("Parse() error = %v", err)
				}

				if got := tree.CanonicalKey(); got != tc.want {
					t.Errorf("CanonicalKey() of %s = %s, want %s", tree, got, tc.want)
				}
			})
		}
	})
}

func TestExprIsLeaf(t *testing.T) {
	leaf, err := Parse(steps(7))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if !leaf.IsLeaf() {
		t.Error("a single value should be a leaf")
	}

	tree, err := Parse(steps(1, 2, Add))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if tree.IsLeaf() {
		t.Error("an operation should not be a leaf")
	}
	if !tree.Left.IsLeaf() || !tree.Right.IsLeaf() {
		t.Error("the operands of 1+2 should both be leaves")
	}
}

func TestExprNilHandling(t *testing.T) {
	var e *Expr

	if got := e.String(); got != "<nil>" {
		t.Errorf("String() on nil = %q, want %q", got, "<nil>")
	}
	if got := e.CanonicalKey(); got != "<nil>" {
		t.Errorf("CanonicalKey() on nil = %q, want %q", got, "<nil>")
	}
	if e.IsLeaf() {
		t.Error("IsLeaf() on nil = true, want false")
	}
}
