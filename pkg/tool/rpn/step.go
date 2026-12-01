package rpn

import (
	"fmt"
)

type StepType int

const (
	ValueStep StepType = iota
	OpStep
)

type Step struct {
	Type StepType

	Value *Number

	Op Op
}

func NewValueStep(value *Number) (Step, error) {
	if value == nil {
		return Step{}, ErrNilValue
	}

	return Step{
		Type:  ValueStep,
		Value: value,
	}, nil
}

func NewOpStep(op Op) (Step, error) {
	if op < Add || op > Div {
		return Step{}, fmt.Errorf("%w: %d", ErrInvalidOperator, op)
	}

	return Step{
		Type: OpStep,
		Op:   op,
	}, nil
}

func MustNewOpStep(op Op) Step {
	step, err := NewOpStep(op)
	if err != nil {
		panic(err)
	}

	return step
}
