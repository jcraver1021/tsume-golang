package rpn_test

import (
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

func TestEval(t *testing.T) {
	testCases := []struct {
		name    string
		steps   []Step
		want    int
		wantErr bool
	}{
		{
			name: "addition",
			steps: []Step{
				NewValueStep(1),
				NewValueStep(2),
				MustNewOpStep(Add),
			},
			want: 3,
		},
		{
			name: "subtraction",
			steps: []Step{
				NewValueStep(5),
				NewValueStep(3),
				MustNewOpStep(Sub),
			},
			want: 2,
		},
		{
			name: "multiplication",
			steps: []Step{
				NewValueStep(2),
				NewValueStep(3),
				MustNewOpStep(Mul),
			},
			want: 6,
		},
		{
			name: "division",
			steps: []Step{
				NewValueStep(6),
				NewValueStep(3),
				MustNewOpStep(Div),
			},
			want: 2,
		},
		{
			name: "complex expression",
			steps: []Step{
				NewValueStep(1),
				NewValueStep(2),
				MustNewOpStep(Add),
				NewValueStep(3),
				MustNewOpStep(Sub),
			},
			want: 0,
		},
		{
			name: "not enough operands",
			steps: []Step{
				MustNewOpStep(Add),
			},
			wantErr: true,
		},
		{
			name: "division by zero",
			steps: []Step{
				NewValueStep(1),
				NewValueStep(0),
				MustNewOpStep(Div),
			},
			wantErr: true,
		},
		{
			name: "invalid expression",
			steps: []Step{
				NewValueStep(1),
				NewValueStep(2),
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Eval(tc.steps)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Eval(%v) error = %v, wantErr %v", tc.steps, err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if got != tc.want {
				t.Errorf("Eval(%v) = %d, want %d", tc.steps, got, tc.want)
			}
		})
	}
}
