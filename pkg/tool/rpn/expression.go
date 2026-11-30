package rpn

import (
	"fmt"
	"slices"
	"strings"
)

type Expr struct {
	Op    Op // None for leaf nodes
	Value *Number
	Left  *Expr
	Right *Expr
}

// Parse builds the expression tree that a sequence of steps describes.
func Parse(steps []Step) (*Expr, error) {
	stack := make([]*Expr, 0, len(steps))

	for _, step := range steps {
		switch step.Type {
		case ValueStep:
			if step.Value == nil {
				return nil, fmt.Errorf("%w: nil value is invalid", ErrInvalidExpression)
			}

			stack = append(stack, &Expr{Op: None, Value: step.Value})
		case OpStep:
			if len(stack) < 2 {
				return nil, fmt.Errorf("%w: not enough operands for operator %s",
					ErrInvalidExpression, step.Op)
			}

			// The top of the stack is the right-hand operand, matching Eval.
			right := stack[len(stack)-1]
			left := stack[len(stack)-2]
			stack = stack[:len(stack)-2]

			stack = append(stack, &Expr{Op: step.Op, Left: left, Right: right})
		default:
			return nil, fmt.Errorf("%w: invalid step type: %d", ErrInvalidExpression, step.Type)
		}
	}

	if len(stack) != 1 {
		return nil, fmt.Errorf("%w: expected one result, got %d", ErrInvalidExpression, len(stack))
	}

	return stack[0], nil
}

// IsLeaf reports whether e holds a value rather than an operation.
func (e *Expr) IsLeaf() bool {
	return e != nil && e.Left == nil && e.Right == nil
}

// precedence orders the operators for parenthesisation. Leaves bind tightest.
func (e *Expr) precedence() int {
	if e.IsLeaf() {
		return 3
	}

	switch e.Op {
	case Mul, Div:
		return 2
	case Add, Sub:
		return 1
	default:
		return 0
	}
}

func (e *Expr) String() string {
	if e == nil {
		return "<nil>"
	}
	if e.IsLeaf() {
		return e.Value.String()
	}

	var b strings.Builder
	b.WriteString(e.child(e.Left, false))
	b.WriteString(e.Op.String())
	b.WriteString(e.child(e.Right, true))

	return b.String()
}

// child renders one operand, wrapping it in parentheses when dropping them would
// change how the expression reads. A right operand of the same precedence needs them
// under - and / (e.g. a-(b-c) is not (a-b)-c).
func (e *Expr) child(c *Expr, isRight bool) string {
	if c == nil {
		return "<nil>"
	}

	needs := c.precedence() < e.precedence()
	if isRight && c.precedence() == e.precedence() && (e.Op == Sub || e.Op == Div) {
		needs = true
	}

	if needs {
		return "(" + c.String() + ")"
	}

	return c.String()
}

// CanonicalKey returns a string that is equal for expressions differing only in the
// order and grouping of commutative operands, so a set of solutions can be
// de-duplicated by it.
//
// Runs of + or * are flattened into one sorted operand list, so ((6*4)*1)*1,
// (6*4)*(1*1) and 6*(4*(1*1)) all key alike. Flattening stops at a different
// operator, and - and / keep their operand order, since neither commutes.
func (e *Expr) CanonicalKey() string {
	if e == nil {
		return "<nil>"
	}
	if e.IsLeaf() {
		return e.Value.String()
	}

	switch e.Op {
	case Add, Mul:
		operands := e.flatten(nil)

		keys := make([]string, 0, len(operands))
		for _, operand := range operands {
			keys = append(keys, operand.CanonicalKey())
		}
		slices.Sort(keys)

		return "(" + e.Op.String() + " " + strings.Join(keys, " ") + ")"
	default:
		return "(" + e.Op.String() + " " + e.Left.CanonicalKey() + " " + e.Right.CanonicalKey() + ")"
	}
}

// flatten collects the operands of a run of one associative operator, so that a+(b+c)
// and (a+b)+c present the same three operands.
func (e *Expr) flatten(into []*Expr) []*Expr {
	for _, child := range []*Expr{e.Left, e.Right} {
		if child == nil {
			continue
		}

		if !child.IsLeaf() && child.Op == e.Op {
			into = child.flatten(into)
			continue
		}

		into = append(into, child)
	}

	return into
}
