package twentyfour

import (
	"errors"

	"tsumegolang/pkg/tool/rpn"
)

const (
	Target = 24
)

var (
	rpnPatterns = [][]rpn.StepType{
		{rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.ValueStep, rpn.OpStep, rpn.ValueStep, rpn.OpStep}, // ((a.b).c).d
		{rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.OpStep}, // (a.b).(c.d)
		{rpn.ValueStep, rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.OpStep, rpn.ValueStep, rpn.OpStep}, // (a.(b.c)).d
		{rpn.ValueStep, rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.ValueStep, rpn.OpStep, rpn.OpStep}, // a.((b.c).d)
		{rpn.ValueStep, rpn.ValueStep, rpn.ValueStep, rpn.ValueStep, rpn.OpStep, rpn.OpStep, rpn.OpStep}, // a.(b.(c.d))
	}
	operators = []rpn.Op{rpn.Add, rpn.Sub, rpn.Mul, rpn.Div}
)

type Hand [4]int

type Ops [3]rpn.Op

var (
	ErrInvalidHandSpec  = errors.New("invalid hand specification")
	ErrInvalidCardRange = errors.New("invalid card range")
)
