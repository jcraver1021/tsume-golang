package rpn_test

import (
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

func TestValidOperands(t *testing.T) {
	testCases := []struct {
		name string
		op   Op
		i, j int
		want bool
	}{
		{name: "add", op: Add, i: 1, j: 2, want: true},
		{name: "sub", op: Sub, i: 1, j: 2, want: true},
		{name: "mul", op: Mul, i: 1, j: 2, want: true},
		{name: "div", op: Div, i: 4, j: 2, want: true},
		{name: "div by zero", op: Div, i: 4, j: 0, want: false},
		{name: "none", op: None, i: 1, j: 2, want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.op.ValidOperands(tc.i, tc.j); got != tc.want {
				t.Errorf("ValidOperands(%d, %d) = %v, want %v", tc.i, tc.j, got, tc.want)
			}
		})
	}
}
