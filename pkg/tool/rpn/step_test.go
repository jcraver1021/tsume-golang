package rpn_test

import (
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

func TestNewValueStep(t *testing.T) {
	testCases := []struct {
		name  string
		value int
	}{
		{name: "zero", value: 0},
		{name: "positive", value: 42},
		{name: "negative", value: -42},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			step := NewValueStep(tc.value)
			if step.Type != ValueStep {
				t.Errorf("Type = %v, want %v", step.Type, ValueStep)
			}
			if step.Value != tc.value {
				t.Errorf("Value = %d, want %d", step.Value, tc.value)
			}
		})
	}
}

func TestNewOpStep(t *testing.T) {
	testCases := []struct {
		name    string
		op      Op
		wantErr bool
	}{
		{name: "add", op: Add},
		{name: "sub", op: Sub},
		{name: "mul", op: Mul},
		{name: "div", op: Div},
		{name: "none", op: None, wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			step, err := NewOpStep(tc.op)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NewOpStep(%v) error = %v, wantErr %v", tc.op, err, tc.wantErr)
			}
			if tc.wantErr {
				return
			}
			if step.Type != OpStep {
				t.Errorf("Type = %v, want %v", step.Type, OpStep)
			}
			if step.Op != tc.op {
				t.Errorf("Op = %v, want %v", step.Op, tc.op)
			}
		})
	}
}

func TestMustNewOpStep(t *testing.T) {
	testCases := []struct {
		name string
		op   Op
	}{
		{name: "add", op: Add},
		{name: "sub", op: Sub},
		{name: "mul", op: Mul},
		{name: "div", op: Div},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			step := MustNewOpStep(tc.op)
			if step.Type != OpStep {
				t.Errorf("Type = %v, want %v", step.Type, OpStep)
			}
			if step.Op != tc.op {
				t.Errorf("Op = %v, want %v", step.Op, tc.op)
			}
		})
	}

	t.Run("invalid operator", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("MustNewOpStep(None) did not panic")
			}
		}()

		MustNewOpStep(None)
	})
}
