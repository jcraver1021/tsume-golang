package rpn_test

import (
	"fmt"
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

// mustValueStep mirrors MustNewOpStep, so that test tables can be written as
// literals.
func mustValueStep(value *Number) Step {
	step, err := NewValueStep(value)
	if err != nil {
		panic(err)
	}

	return step
}

func numberString(n *Number) string {
	if n == nil {
		return "<nil>"
	}

	switch n.Type() {
	case Integer:
		v, _ := n.Integer()
		return fmt.Sprintf("int(%d)", v)
	case Float:
		v, _ := n.Float()
		return fmt.Sprintf("float(%v)", v)
	case Rational:
		v, _ := n.Rational()
		return fmt.Sprintf("rat(%s)", v.RatString())
	default:
		return fmt.Sprintf("unknown(%d)", n.Type())
	}
}

// numbersEqual adds nil handling around Number.Equal, which has a pointer receiver
// and so cannot be called on a nil Number.
func numbersEqual(a, b *Number) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Equal(b)
}

func numberStrings(numbers []*Number) []string {
	s := make([]string, len(numbers))
	for i, n := range numbers {
		s[i] = numberString(n)
	}

	return s
}

func numberSlicesEqual(got, want []*Number) bool {
	if len(got) != len(want) {
		return false
	}

	for i := range got {
		if !numbersEqual(got[i], want[i]) {
			return false
		}
	}

	return true
}

func TestEval(t *testing.T) {
	testCases := []struct {
		name    string
		steps   []Step
		want    Result
		wantErr bool
	}{
		// --- integers ---
		{
			name: "integer addition",
			steps: []Step{
				mustValueStep(NewInteger(2)),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Add),
			},
			want: Result{Value: NewInteger(5), IntermediateResults: []*Number{NewInteger(5)}},
		},
		{
			name: "integer subtraction keeps operand order",
			steps: []Step{
				mustValueStep(NewInteger(5)),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Sub),
			},
			want: Result{Value: NewInteger(2), IntermediateResults: []*Number{NewInteger(2)}},
		},
		{
			name: "integer multiplication",
			steps: []Step{
				mustValueStep(NewInteger(2)),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Mul),
			},
			want: Result{Value: NewInteger(6), IntermediateResults: []*Number{NewInteger(6)}},
		},
		{
			name: "integer division keeps operand order",
			steps: []Step{
				mustValueStep(NewInteger(6)),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Div),
			},
			want: Result{Value: NewInteger(2), IntermediateResults: []*Number{NewInteger(2)}},
		},
		{
			name: "integer division truncates",
			steps: []Step{
				mustValueStep(NewInteger(7)),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Div),
			},
			want: Result{Value: NewInteger(2), IntermediateResults: []*Number{NewInteger(2)}},
		},
		{
			name: "integer division by zero",
			steps: []Step{
				mustValueStep(NewInteger(6)),
				mustValueStep(NewInteger(0)),
				MustNewOpStep(Div),
			},
			wantErr: true,
		},
		{
			name: "integer multi-step expression",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				mustValueStep(NewInteger(2)),
				MustNewOpStep(Add),
				mustValueStep(NewInteger(3)),
				MustNewOpStep(Sub),
			},
			want: Result{
				Value:               NewInteger(0),
				IntermediateResults: []*Number{NewInteger(3), NewInteger(0)},
			},
		},

		// --- floats ---
		{
			name: "float addition",
			steps: []Step{
				mustValueStep(NewFloat(2.5)),
				mustValueStep(NewFloat(3.25)),
				MustNewOpStep(Add),
			},
			want: Result{Value: NewFloat(5.75), IntermediateResults: []*Number{NewFloat(5.75)}},
		},
		{
			name: "float subtraction keeps operand order",
			steps: []Step{
				mustValueStep(NewFloat(5.5)),
				mustValueStep(NewFloat(3.25)),
				MustNewOpStep(Sub),
			},
			want: Result{Value: NewFloat(2.25), IntermediateResults: []*Number{NewFloat(2.25)}},
		},
		{
			name: "float multiplication",
			steps: []Step{
				mustValueStep(NewFloat(2.5)),
				mustValueStep(NewFloat(4.0)),
				MustNewOpStep(Mul),
			},
			want: Result{Value: NewFloat(10.0), IntermediateResults: []*Number{NewFloat(10.0)}},
		},
		{
			name: "float division keeps operand order",
			steps: []Step{
				mustValueStep(NewFloat(6.0)),
				mustValueStep(NewFloat(3.0)),
				MustNewOpStep(Div),
			},
			want: Result{Value: NewFloat(2.0), IntermediateResults: []*Number{NewFloat(2.0)}},
		},
		{
			name: "float division does not truncate",
			steps: []Step{
				mustValueStep(NewFloat(7.0)),
				mustValueStep(NewFloat(3.0)),
				MustNewOpStep(Div),
			},
			want: Result{
				Value:               NewFloat(7.0 / 3.0),
				IntermediateResults: []*Number{NewFloat(7.0 / 3.0)},
			},
		},
		{
			name: "float division by zero",
			steps: []Step{
				mustValueStep(NewFloat(6.0)),
				mustValueStep(NewFloat(0.0)),
				MustNewOpStep(Div),
			},
			wantErr: true,
		},
		{
			name: "float multi-step expression",
			steps: []Step{
				mustValueStep(NewFloat(1.5)),
				mustValueStep(NewFloat(2.5)),
				MustNewOpStep(Add),
				mustValueStep(NewFloat(4.0)),
				MustNewOpStep(Sub),
			},
			want: Result{
				Value:               NewFloat(0.0),
				IntermediateResults: []*Number{NewFloat(4.0), NewFloat(0.0)},
			},
		},

		// --- rationals ---
		{
			name: "rational addition",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(1, 3)),
				MustNewOpStep(Add),
			},
			want: Result{Value: MustNewRational(5, 6), IntermediateResults: []*Number{MustNewRational(5, 6)}},
		},
		{
			name: "rational subtraction keeps operand order",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(1, 3)),
				MustNewOpStep(Sub),
			},
			want: Result{Value: MustNewRational(1, 6), IntermediateResults: []*Number{MustNewRational(1, 6)}},
		},
		{
			name: "rational multiplication",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(2, 3)),
				MustNewOpStep(Mul),
			},
			want: Result{Value: MustNewRational(1, 3), IntermediateResults: []*Number{MustNewRational(1, 3)}},
		},
		{
			name: "rational division keeps operand order",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(2, 3)),
				MustNewOpStep(Div),
			},
			want: Result{Value: MustNewRational(3, 4), IntermediateResults: []*Number{MustNewRational(3, 4)}},
		},
		{
			name: "rational division by zero",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(0, 1)),
				MustNewOpStep(Div),
			},
			wantErr: true,
		},
		{
			name: "rational avoids a truncation false positive",
			steps: []Step{
				mustValueStep(MustNewRational(25, 1)),
				mustValueStep(MustNewRational(3, 1)),
				MustNewOpStep(Div),
				mustValueStep(MustNewRational(3, 1)),
				MustNewOpStep(Mul),
			},
			want: Result{
				Value:               MustNewRational(25, 1),
				IntermediateResults: []*Number{MustNewRational(25, 3), MustNewRational(25, 1)},
			},
		},
		{
			name: "rational finds 3 3 8 8",
			steps: []Step{
				mustValueStep(MustNewRational(8, 1)),
				mustValueStep(MustNewRational(3, 1)),
				mustValueStep(MustNewRational(8, 1)),
				mustValueStep(MustNewRational(3, 1)),
				MustNewOpStep(Div),
				MustNewOpStep(Sub),
				MustNewOpStep(Div),
			},
			want: Result{
				Value: MustNewRational(24, 1),
				IntermediateResults: []*Number{
					MustNewRational(8, 3),
					MustNewRational(1, 3),
					MustNewRational(24, 1),
				},
			},
		},

		// --- cross-cutting ---
		{
			name: "single value needs no operator",
			steps: []Step{
				mustValueStep(NewInteger(7)),
			},
			want: Result{Value: NewInteger(7), IntermediateResults: []*Number{}},
		},
		{
			name: "mismatched integer and float",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				mustValueStep(NewFloat(2.0)),
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "mismatched integer and rational",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				mustValueStep(MustNewRational(1, 2)),
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "mismatched float and rational",
			steps: []Step{
				mustValueStep(NewFloat(1.0)),
				mustValueStep(MustNewRational(1, 2)),
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "not enough operands",
			steps: []Step{
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "one operand is not enough",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "leftover operands",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				mustValueStep(NewInteger(2)),
			},
			wantErr: true,
		},
		{
			name:    "no steps",
			steps:   []Step{},
			wantErr: true,
		},
		{
			name:    "invalid step type",
			steps:   []Step{{Type: StepType(99)}},
			wantErr: true,
		},
		{
			name:    "value step with no value",
			steps:   []Step{{Type: ValueStep}},
			wantErr: true,
		},
		{
			name: "value step with no value before an operator",
			steps: []Step{
				{Type: ValueStep},
				mustValueStep(NewInteger(1)),
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "value step with no value after a value",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				{Type: ValueStep},
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Eval(tc.steps)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Eval() error = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}

			if !numbersEqual(got.Value, tc.want.Value) {
				t.Errorf("Eval() = %s, want %s", numberString(got.Value), numberString(tc.want.Value))
			}
			if !numberSlicesEqual(got.IntermediateResults, tc.want.IntermediateResults) {
				t.Errorf("Eval() intermediate results = %v, want %v",
					numberStrings(got.IntermediateResults), numberStrings(tc.want.IntermediateResults))
			}
		})
	}
}

// TestEvalPreservesValueType covers that a result carries the same number type as the
// operands it came from.
func TestEvalPreservesValueType(t *testing.T) {
	testCases := []struct {
		name  string
		steps []Step
		want  NumberType
	}{
		{
			name: "integer",
			steps: []Step{
				mustValueStep(NewInteger(1)),
				mustValueStep(NewInteger(2)),
				MustNewOpStep(Add),
			},
			want: Integer,
		},
		{
			name: "float",
			steps: []Step{
				mustValueStep(NewFloat(1.0)),
				mustValueStep(NewFloat(2.0)),
				MustNewOpStep(Add),
			},
			want: Float,
		},
		{
			name: "rational",
			steps: []Step{
				mustValueStep(MustNewRational(1, 2)),
				mustValueStep(MustNewRational(1, 3)),
				MustNewOpStep(Add),
			},
			want: Rational,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Eval(tc.steps)
			if err != nil {
				t.Fatalf("Eval() error = %v", err)
			}
			if got.Value.Type() != tc.want {
				t.Errorf("Value type = %v, want %v", got.Value.Type(), tc.want)
			}
			for i, intermediate := range got.IntermediateResults {
				if intermediate.Type() != tc.want {
					t.Errorf("intermediate %d type = %v, want %v", i, intermediate.Type(), tc.want)
				}
			}
		})
	}
}

// TestEvalReuse covers that evaluating the same steps twice gives the same answer,
// so a caller may hold on to a []Step and reuse it.
func TestEvalReuse(t *testing.T) {
	steps := []Step{
		mustValueStep(MustNewRational(7, 1)),
		mustValueStep(MustNewRational(2, 1)),
		MustNewOpStep(Div),
	}

	first, err := Eval(steps)
	if err != nil {
		t.Fatalf("Eval() error = %v", err)
	}

	second, err := Eval(steps)
	if err != nil {
		t.Fatalf("Eval() on reuse error = %v", err)
	}

	if !numbersEqual(first.Value, second.Value) {
		t.Errorf("re-evaluating gave %s then %s", numberString(first.Value), numberString(second.Value))
	}
	if want := MustNewRational(7, 2); !numbersEqual(first.Value, want) {
		t.Errorf("Eval() = %s, want %s", numberString(first.Value), numberString(want))
	}
}
