package rpn

import (
	"fmt"
	"math/big"
	"strconv"
)

type Op int

const (
	None Op = iota
	Add
	Sub
	Mul
	Div
)

func (op Op) String() string {
	switch op {
	case Add:
		return "+"
	case Sub:
		return "-"
	case Mul:
		return "*"
	case Div:
		return "/"
	case None:
		return "none"
	default:
		return fmt.Sprintf("Op(%d)", int(op))
	}
}

type NumberType int

const (
	Integer NumberType = iota
	Float
	Rational
)

func (t NumberType) String() string {
	switch t {
	case Integer:
		return "integer"
	case Float:
		return "float"
	case Rational:
		return "rational"
	default:
		return fmt.Sprintf("NumberType(%d)", int(t))
	}
}

type Number struct {
	numberType NumberType

	intValue   int
	ratValue   *big.Rat
	floatValue float64
}

func NewInteger(n int) *Number {
	return &Number{
		numberType: Integer,
		intValue:   n,
	}
}

func NewFloat(f float64) *Number {
	return &Number{
		numberType: Float,
		floatValue: f,
	}
}

// NewRational returns a Number holding p/q. A zero denominator is an error here,
// where big.NewRat would panic.
func NewRational(p, q int) (*Number, error) {
	if q == 0 {
		return nil, fmt.Errorf("%w: %d/%d", ErrZeroDenominator, p, q)
	}

	return newRational(big.NewRat(int64(p), int64(q))), nil
}

// MustNewRational is NewRational for denominators known good at the call site, such
// as literals. It panics when q is zero.
func MustNewRational(p, q int) *Number {
	n, err := NewRational(p, q)
	if err != nil {
		panic(err)
	}

	return n
}

// newRational wraps an existing big.Rat, so that the rational operators do not each
// have to assemble a Number by hand.
func newRational(r *big.Rat) *Number {
	return &Number{
		numberType: Rational,
		ratValue:   r,
	}
}

func (n *Number) Type() NumberType {
	return n.numberType
}

// String renders the value without its type (e.g. 5, 3.25, 8/3).
func (n *Number) String() string {
	if n == nil {
		return "<nil>"
	}

	switch n.Type() {
	case Integer:
		return strconv.Itoa(n.intValue)
	case Float:
		return strconv.FormatFloat(n.floatValue, 'g', -1, 64)
	case Rational:
		return n.ratValue.RatString()
	default:
		return fmt.Sprintf("<%s>", n.Type())
	}
}

func (n *Number) Integer() (int, error) {
	if n.Type() != Integer {
		return 0, fmt.Errorf("%w: have %s, want %s", ErrWrongType, n.Type(), Integer)
	}

	return n.intValue, nil
}

func (n *Number) Float() (float64, error) {
	if n.Type() != Float {
		return 0, fmt.Errorf("%w: have %s, want %s", ErrWrongType, n.Type(), Float)
	}

	return n.floatValue, nil
}

// Rational returns a copy of the rational value.
func (n *Number) Rational() (*big.Rat, error) {
	if n.Type() != Rational {
		return nil, fmt.Errorf("%w: have %s, want %s", ErrWrongType, n.Type(), Rational)
	}

	return new(big.Rat).Set(n.ratValue), nil
}

// Equal reports whether n and m hold the same type and the same value.
func (n *Number) Equal(m *Number) bool {
	if m == nil {
		return false
	}
	if n.Type() != m.Type() {
		return false
	}

	switch n.Type() {
	case Integer:
		return n.intValue == m.intValue
	case Float:
		return n.floatValue == m.floatValue
	case Rational:
		return n.ratValue.Cmp(m.ratValue) == 0
	default:
		return false
	}
}

// Operate applies op to n and m, which must share a NumberType, and returns the
// result as a new Number.
func (n *Number) Operate(op Op, m *Number) (*Number, error) {
	if n.Type() != m.Type() {
		return nil, fmt.Errorf("%w: %s and %s", ErrMismatchedTypes, n.Type(), m.Type())
	}

	switch n.Type() {
	case Integer:
		v, err := arith(op, n.intValue, m.intValue)
		if err != nil {
			return nil, err
		}

		return NewInteger(v), nil
	case Float:
		v, err := arith(op, n.floatValue, m.floatValue)
		if err != nil {
			return nil, err
		}

		return NewFloat(v), nil
	case Rational:
		v, err := ratArith(op, n.ratValue, m.ratValue)
		if err != nil {
			return nil, err
		}

		return newRational(v), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownType, n.Type())
	}
}

// arith covers integer and floating point arithmetic together: the operators are
// written the same way for either, and the difference that matters — integer
// division truncating where floating point division does not — follows from T.
func arith[T int | float64](op Op, a, b T) (T, error) {
	var zero T

	switch op {
	case Add:
		return a + b, nil
	case Sub:
		return a - b, nil
	case Mul:
		return a * b, nil
	case Div:
		if b == 0 {
			return zero, ErrDivideByZero
		}

		return a / b, nil
	default:
		return zero, fmt.Errorf("%w: %d", ErrInvalidOperation, op)
	}
}

// ratArith is arith for rationals, which big.Rat spells as methods rather than
// operators and so cannot share the generic implementation.
func ratArith(op Op, a, b *big.Rat) (*big.Rat, error) {
	switch op {
	case Add:
		return new(big.Rat).Add(a, b), nil
	case Sub:
		return new(big.Rat).Sub(a, b), nil
	case Mul:
		return new(big.Rat).Mul(a, b), nil
	case Div:
		if b.Sign() == 0 {
			return nil, ErrDivideByZero
		}

		return new(big.Rat).Quo(a, b), nil
	default:
		return nil, fmt.Errorf("%w: %d", ErrInvalidOperation, op)
	}
}
