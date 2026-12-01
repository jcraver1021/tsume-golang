package rpn_test

import (
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

func TestNewValueStep(t *testing.T) {
	testCases := []struct {
		name    string
		value   *Number
		wantErr bool
	}{
		{name: "nil value", value: nil, wantErr: true},
		{name: "int zero", value: NewInteger(0), wantErr: false},
		{name: "int positive", value: NewInteger(42), wantErr: false},
		{name: "int negative", value: NewInteger(-42), wantErr: false},
		{name: "float zero", value: NewFloat(0.0), wantErr: false},
		{name: "float positive", value: NewFloat(3.14), wantErr: false},
		{name: "float negative", value: NewFloat(-3.14), wantErr: false},
		{name: "rational zero", value: MustNewRational(0, 1), wantErr: false},
		{name: "rational positive", value: MustNewRational(3, 4), wantErr: false},
		{name: "rational negative", value: MustNewRational(-3, 4), wantErr: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			step, err := NewValueStep(tc.value)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NewValueStep(%v) error = %v, wantErr %v", tc.value, err, tc.wantErr)
			}

			if tc.wantErr {
				return
			}

			if step.Type != ValueStep {
				t.Errorf("Type = %v, want %v", step.Type, ValueStep)
			}
			if step.Value != tc.value {
				t.Errorf("Value = %v, want %v", step.Value, tc.value)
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
