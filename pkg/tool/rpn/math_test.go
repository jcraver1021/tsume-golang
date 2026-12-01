package rpn_test

import (
	"errors"
	"math"
	"math/big"
	"testing"

	. "tsumegolang/pkg/tool/rpn"
)

func TestIntegerMath(t *testing.T) {
	testCases := []struct {
		name    string
		a, b    int
		op      Op
		want    int
		wantErr bool
	}{
		{
			name:    "addition",
			a:       2,
			b:       3,
			op:      Add,
			want:    5,
			wantErr: false,
		},
		{
			name:    "subtraction",
			a:       5,
			b:       3,
			op:      Sub,
			want:    2,
			wantErr: false,
		},
		{
			name:    "multiplication",
			a:       2,
			b:       3,
			op:      Mul,
			want:    6,
			wantErr: false,
		},
		{
			name:    "division",
			a:       6,
			b:       3,
			op:      Div,
			want:    2,
			wantErr: false,
		},
		{
			name:    "division by zero",
			a:       6,
			b:       0,
			op:      Div,
			want:    0,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewInteger(tc.a)
			b := NewInteger(tc.b)
			got, err := a.Operate(tc.op, b)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error: %v, got: %v", tc.wantErr, err)
			}
			if !tc.wantErr {
				gotInt, err := got.Integer()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if gotInt != tc.want {
					t.Fatalf("expected: %v, got: %v", tc.want, gotInt)
				}
			}
		})
	}
}

func TestFloatMath(t *testing.T) {
	testCases := []struct {
		name    string
		a, b    float64
		op      Op
		want    float64
		wantErr bool
	}{
		{
			name:    "addition",
			a:       2.0,
			b:       3.0,
			op:      Add,
			want:    5.0,
			wantErr: false,
		},
		{
			name:    "subtraction",
			a:       5.0,
			b:       3.0,
			op:      Sub,
			want:    2.0,
			wantErr: false,
		},
		{
			name:    "multiplication",
			a:       2.0,
			b:       3.0,
			op:      Mul,
			want:    6.0,
			wantErr: false,
		},
		{
			name:    "division",
			a:       6.0,
			b:       3.0,
			op:      Div,
			want:    2.0,
			wantErr: false,
		},
		{
			name:    "division by zero",
			a:       6.0,
			b:       0.0,
			op:      Div,
			want:    0.0,
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewFloat(tc.a)
			b := NewFloat(tc.b)
			got, err := a.Operate(tc.op, b)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error: %v, got: %v", tc.wantErr, err)
			}
			if !tc.wantErr {
				gotFloat, err := got.Float()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if gotFloat != tc.want {
					t.Fatalf("expected: %v, got: %v", tc.want, gotFloat)
				}
			}
		})
	}
}

func TestRationalMath(t *testing.T) {
	testCases := []struct {
		name    string
		a, b    [2]int // representing rational numbers as [numerator, denominator]
		op      Op
		want    [2]int
		wantErr bool
	}{
		{
			name:    "addition",
			a:       [2]int{1, 2},
			b:       [2]int{1, 3},
			op:      Add,
			want:    [2]int{5, 6},
			wantErr: false,
		},
		{
			name:    "subtraction",
			a:       [2]int{1, 2},
			b:       [2]int{1, 3},
			op:      Sub,
			want:    [2]int{1, 6},
			wantErr: false,
		},
		{
			name:    "multiplication",
			a:       [2]int{1, 2},
			b:       [2]int{2, 3},
			op:      Mul,
			want:    [2]int{1, 3},
			wantErr: false,
		},
		{
			name:    "division",
			a:       [2]int{1, 2},
			b:       [2]int{2, 3},
			op:      Div,
			want:    [2]int{3, 4},
			wantErr: false,
		},
		{
			name:    "division by zero",
			a:       [2]int{1, 2},
			b:       [2]int{0, 1},
			op:      Div,
			want:    [2]int{0, 1},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			a := MustNewRational(tc.a[0], tc.a[1])
			b := MustNewRational(tc.b[0], tc.b[1])
			got, err := a.Operate(tc.op, b)
			if (err != nil) != tc.wantErr {
				t.Fatalf("expected error: %v, got: %v", tc.wantErr, err)
			}
			if !tc.wantErr {
				gotRat, err := got.Rational()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				wantRat := big.NewRat(int64(tc.want[0]), int64(tc.want[1]))
				if gotRat.Cmp(wantRat) != 0 {
					t.Fatalf("expected: %v, got: %v", wantRat, gotRat)
				}
			}
		})
	}
}

func TestEqual(t *testing.T) {
	testCases := []struct {
		name string
		a, b *Number
		want bool
	}{
		{name: "equal integers", a: NewInteger(42), b: NewInteger(42), want: true},
		{name: "different integers", a: NewInteger(42), b: NewInteger(43), want: false},
		{name: "equal negative integers", a: NewInteger(-42), b: NewInteger(-42), want: true},
		{name: "equal floats", a: NewFloat(3.25), b: NewFloat(3.25), want: true},
		{name: "different floats", a: NewFloat(3.25), b: NewFloat(3.5), want: false},
		{name: "negative zero float", a: NewFloat(0.0), b: NewFloat(math.Copysign(0, -1)), want: true},
		{name: "equal rationals", a: MustNewRational(3, 4), b: MustNewRational(3, 4), want: true},
		{name: "different rationals", a: MustNewRational(3, 4), b: MustNewRational(2, 3), want: false},
		{name: "unreduced rational is equal", a: MustNewRational(1, 3), b: MustNewRational(2, 6), want: true},
		{name: "negative rational forms", a: MustNewRational(-1, 3), b: MustNewRational(1, -3), want: true},
		{name: "integer and float", a: NewInteger(2), b: NewFloat(2.0), want: false},
		{name: "integer and rational", a: NewInteger(2), b: MustNewRational(2, 1), want: false},
		{name: "float and rational", a: NewFloat(0.5), b: MustNewRational(1, 2), want: false},
		{name: "nil argument", a: NewInteger(1), b: nil, want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Equal(tc.b); got != tc.want {
				t.Errorf("Equal() = %v, want %v", got, tc.want)
			}
			if tc.b == nil {
				return
			}
			if got := tc.b.Equal(tc.a); got != tc.want {
				t.Errorf("Equal() reversed = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestEqualNaN documents that a NaN float is not equal to itself, following ==.
func TestEqualNaN(t *testing.T) {
	nan := NewFloat(math.NaN())
	if nan.Equal(nan) {
		t.Error("Equal() on NaN = true, want false")
	}
}

// TestRationalReturnsACopy covers the copy documented on Rational: mutating the
// returned big.Rat must not change the Number.
func TestRationalReturnsACopy(t *testing.T) {
	n := MustNewRational(1, 2)

	got, err := n.Rational()
	if err != nil {
		t.Fatalf("Rational() error = %v", err)
	}

	got.SetInt64(99)

	again, err := n.Rational()
	if err != nil {
		t.Fatalf("Rational() error = %v", err)
	}
	if want := big.NewRat(1, 2); again.Cmp(want) != 0 {
		t.Errorf("Rational() = %s after the caller mutated an earlier return, want %s",
			again.RatString(), want.RatString())
	}
	if !n.Equal(MustNewRational(1, 2)) {
		t.Error("the Number itself changed when the caller mutated Rational()'s return")
	}
}

// TestOperateResultIsNotAliased covers that an operand cannot be changed through the
// result of an operation.
func TestOperateResultIsNotAliased(t *testing.T) {
	a := MustNewRational(1, 2)
	b := MustNewRational(1, 3)

	sum, err := a.Operate(Add, b)
	if err != nil {
		t.Fatalf("Operate() error = %v", err)
	}

	got, err := sum.Rational()
	if err != nil {
		t.Fatalf("Rational() error = %v", err)
	}
	got.SetInt64(99)

	if !a.Equal(MustNewRational(1, 2)) {
		t.Error("left operand changed")
	}
	if !b.Equal(MustNewRational(1, 3)) {
		t.Error("right operand changed")
	}
	if !sum.Equal(MustNewRational(5, 6)) {
		t.Error("result changed")
	}
}

func TestNewRational(t *testing.T) {
	testCases := []struct {
		name    string
		p, q    int
		want    string
		wantErr bool
	}{
		{name: "proper fraction", p: 3, q: 4, want: "3/4"},
		{name: "reduces", p: 2, q: 6, want: "1/3"},
		{name: "whole number", p: 6, q: 3, want: "2"},
		{name: "negative numerator", p: -3, q: 4, want: "-3/4"},
		{name: "negative denominator", p: 3, q: -4, want: "-3/4"},
		{name: "zero numerator", p: 0, q: 5, want: "0"},
		{name: "zero denominator", p: 1, q: 0, wantErr: true},
		{name: "zero over zero", p: 0, q: 0, wantErr: true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewRational(tc.p, tc.q)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NewRational(%d, %d) error = %v, wantErr %v", tc.p, tc.q, err, tc.wantErr)
			}
			if tc.wantErr {
				if !errors.Is(err, ErrZeroDenominator) {
					t.Errorf("error = %v, want one matching ErrZeroDenominator", err)
				}
				return
			}

			rat, err := got.Rational()
			if err != nil {
				t.Fatalf("Rational() error = %v", err)
			}
			if rat.RatString() != tc.want {
				t.Errorf("NewRational(%d, %d) = %s, want %s", tc.p, tc.q, rat.RatString(), tc.want)
			}
		})
	}
}

func TestMustNewRational(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		if got := MustNewRational(3, 4); !got.Equal(MustNewRational(3, 4)) {
			t.Error("MustNewRational(3, 4) did not round-trip")
		}
	})

	t.Run("zero denominator panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("MustNewRational(1, 0) did not panic")
			}
		}()

		MustNewRational(1, 0)
	})
}

func TestAccessorErrors(t *testing.T) {
	testCases := []struct {
		name string
		call func() error
	}{
		{name: "Integer on float", call: func() error { _, err := NewFloat(1).Integer(); return err }},
		{name: "Integer on rational", call: func() error { _, err := MustNewRational(1, 2).Integer(); return err }},
		{name: "Float on integer", call: func() error { _, err := NewInteger(1).Float(); return err }},
		{name: "Float on rational", call: func() error { _, err := MustNewRational(1, 2).Float(); return err }},
		{name: "Rational on integer", call: func() error { _, err := NewInteger(1).Rational(); return err }},
		{name: "Rational on float", call: func() error { _, err := NewFloat(1).Rational(); return err }},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if err == nil {
				t.Fatal("expected an error")
			}
			if !errors.Is(err, ErrWrongType) {
				t.Errorf("error = %v, want one matching ErrWrongType", err)
			}
		})
	}
}

func TestAccessorsSucceedOnMatchingType(t *testing.T) {
	if _, err := NewInteger(1).Integer(); err != nil {
		t.Errorf("Integer() on an integer: %v", err)
	}
	if _, err := NewFloat(1).Float(); err != nil {
		t.Errorf("Float() on a float: %v", err)
	}
	if _, err := MustNewRational(1, 2).Rational(); err != nil {
		t.Errorf("Rational() on a rational: %v", err)
	}
}

func TestNumberTypeString(t *testing.T) {
	testCases := []struct {
		numberType NumberType
		want       string
	}{
		{numberType: Integer, want: "integer"},
		{numberType: Float, want: "float"},
		{numberType: Rational, want: "rational"},
		{numberType: NumberType(99), want: "NumberType(99)"},
	}

	for _, tc := range testCases {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.numberType.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOpString(t *testing.T) {
	testCases := []struct {
		op   Op
		want string
	}{
		{op: Add, want: "+"},
		{op: Sub, want: "-"},
		{op: Mul, want: "*"},
		{op: Div, want: "/"},
		{op: None, want: "none"},
		{op: Op(99), want: "Op(99)"},
	}

	for _, tc := range testCases {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.op.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNumberString(t *testing.T) {
	testCases := []struct {
		name   string
		number *Number
		want   string
	}{
		{name: "integer", number: NewInteger(42), want: "42"},
		{name: "negative integer", number: NewInteger(-42), want: "-42"},
		{name: "float", number: NewFloat(3.25), want: "3.25"},
		{name: "whole float", number: NewFloat(4), want: "4"},
		{name: "rational", number: MustNewRational(8, 3), want: "8/3"},
		{name: "whole rational", number: MustNewRational(6, 3), want: "2"},
		{name: "negative rational", number: MustNewRational(-1, 3), want: "-1/3"},
		{name: "nil", number: nil, want: "<nil>"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.number.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}
