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

	Value    int
	hasValue bool

	Op Op
}

func NewValueStep(value int) Step {
	return Step{
		Type:     ValueStep,
		Value:    value,
		hasValue: true,
	}
}

func NewOpStep(op Op) (step Step, err error) {
	if op < Add || op > Div {
		return step, fmt.Errorf("invalid operator: %d", op)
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
