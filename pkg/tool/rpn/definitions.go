package rpn

import (
	"errors"
)

var (
	// math errors
	ErrDivideByZero     = errors.New("division by zero")
	ErrMismatchedTypes  = errors.New("mismatched number types")
	ErrInvalidOperation = errors.New("invalid operation")
	ErrUnknownType      = errors.New("unknown number type")
	ErrWrongType        = errors.New("wrong number type")
	ErrZeroDenominator  = errors.New("zero denominator")

	// calculator errors
	ErrInvalidExpression = errors.New("invalid expression")

	// step errors
	ErrNilValue        = errors.New("value cannot be nil")
	ErrInvalidOperator = errors.New("invalid operator")
)
