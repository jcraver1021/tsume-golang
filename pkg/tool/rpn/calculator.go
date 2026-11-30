package rpn

import (
	"fmt"
)

type Result struct {
	Value               *Number
	IntermediateResults []*Number
}

func NewResult() Result {
	return Result{
		IntermediateResults: make([]*Number, 0),
	}
}

func Eval(steps []Step) (Result, error) {
	result := NewResult()

	// One intermediate result per operator, so the slice does not grow mid-walk.
	operators := 0
	for _, step := range steps {
		if step.Type == OpStep {
			operators++
		}
	}
	if operators > 0 {
		result.IntermediateResults = make([]*Number, 0, operators)
	}

	stack := make([]*Number, 0, len(steps))
	for _, step := range steps {
		switch step.Type {
		case ValueStep:
			// Don't allow nil values on the stack
			if step.Value == nil {
				return result, fmt.Errorf("%w: nil value is invalid", ErrInvalidExpression)
			}

			stack = append(stack, step.Value)
		case OpStep:
			if len(stack) < 2 {
				return result, fmt.Errorf("%w: not enough operands for operator %s",
					ErrInvalidExpression, step.Op)
			}

			// The top of the stack is the right-hand operand (e.g. 5 3 - is 5-3).
			right := stack[len(stack)-1]
			left := stack[len(stack)-2]
			stack = stack[:len(stack)-2]

			res, err := left.Operate(step.Op, right)
			if err != nil {
				return result, err
			}

			stack = append(stack, res)
			result.IntermediateResults = append(result.IntermediateResults, res)
		default:
			return result, fmt.Errorf("%w: invalid step type: %d", ErrInvalidExpression, step.Type)
		}
	}

	if len(stack) != 1 {
		return result, fmt.Errorf("%w: expected one result, got %d", ErrInvalidExpression, len(stack))
	}

	result.Value = stack[0]
	return result, nil
}
