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
// order and grouping of their operands, so that a set of solutions can be
// de-duplicated by it.
func (e *Expr) CanonicalKey() string {
	switch {
	case e == nil:
		return "<nil>"
	case e.IsLeaf():
		return e.Value.String()
	case e.Op == Add || e.Op == Sub:
		return joinRun("+", "-", e.addends(false, nil))
	case e.Op == Mul || e.Op == Div:
		return joinRun("*", "/", e.factors(false, nil))
	default:
		return "(" + e.Op.String() + " " + e.Left.CanonicalKey() + " " + e.Right.CanonicalKey() + ")"
	}
}

// runTerm is one operand of a flattened run. Inverted marks an operand the run
// subtracts rather than adds, or divides by rather than multiplies by.
type runTerm struct {
	inverted bool
	key      string
}

// addends collects the operands of a run of + and -, carrying whether the run so far
// subtracts what it reaches: a-(b-c) contributes a, -b and c.
func (e *Expr) addends(inverted bool, into []runTerm) []runTerm {
	if e == nil {
		return append(into, runTerm{inverted: inverted, key: "<nil>"})
	}

	if !e.IsLeaf() {
		switch e.Op {
		case Add:
			into = e.Left.addends(inverted, into)

			return e.Right.addends(inverted, into)
		case Sub:
			into = e.Left.addends(inverted, into)

			return e.Right.addends(!inverted, into)
		}
	}

	return append(into, runTerm{inverted: inverted, key: e.CanonicalKey()})
}

// factors collects the operands of a run of * and /, carrying whether the run so far
// divides by what it reaches: a/(b/c) contributes a, 1/b and c.
func (e *Expr) factors(inverted bool, into []runTerm) []runTerm {
	if e == nil {
		return append(into, runTerm{inverted: inverted, key: "<nil>"})
	}

	if !e.IsLeaf() {
		switch e.Op {
		case Mul:
			into = e.Left.factors(inverted, into)

			return e.Right.factors(inverted, into)
		case Div:
			into = e.Left.factors(inverted, into)

			return e.Right.factors(!inverted, into)
		}
	}

	return append(into, runTerm{inverted: inverted, key: e.CanonicalKey()})
}

// joinRun renders a flattened run, sorted so that operand order cannot matter.
func joinRun(op, inverse string, terms []runTerm) string {
	keys := make([]string, 0, len(terms))
	for _, term := range terms {
		if term.inverted {
			keys = append(keys, "("+inverse+" "+term.key+")")

			continue
		}

		keys = append(keys, term.key)
	}
	slices.Sort(keys)

	return "(" + op + " " + strings.Join(keys, " ") + ")"
}
