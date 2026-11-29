package rpn

import (
	"fmt"
)

type Result struct {
	Value               int
	IntermediateResults []int
}

func NewResult() Result {
	return Result{
		IntermediateResults: make([]int, 0),
	}
}

func Eval(steps []Step) (Result, error) {
	result := NewResult()

	stack := make([]int, 0, len(steps))
	for _, step := range steps {
		switch step.Type {
		case ValueStep:
			stack = append(stack, step.Value)
		case OpStep:
			if len(stack) < 2 {
				return result, fmt.Errorf("not enough operands for operator %d", step.Op)
			}

			j := stack[len(stack)-1]
			i := stack[len(stack)-2]
			if !step.Op.ValidOperands(i, j) {
				return result, fmt.Errorf("invalid operands for operator %d: %d, %d", step.Op, i, j)
			}

			stack = stack[:len(stack)-2]
			switch step.Op {
			case Add:
				stack = append(stack, i+j)
			case Sub:
				stack = append(stack, i-j)
			case Mul:
				stack = append(stack, i*j)
			case Div:
				stack = append(stack, i/j)
			}

			result.IntermediateResults = append(result.IntermediateResults, stack[len(stack)-1])
		default:
			return result, fmt.Errorf("invalid step type: %d", step.Type)
		}
	}

	if len(stack) != 1 {
		return result, fmt.Errorf("invalid expression: expected one result, got %d", len(stack))
	}

	result.Value = stack[0]
	return result, nil
}
