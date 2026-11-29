package rpn

type Op int

const (
	None Op = iota
	Add
	Sub
	Mul
	Div
)

func (op Op) ValidOperands(i, j int) bool {
	switch op {
	case Add, Sub, Mul:
		return true
	case Div:
		return j != 0
	default:
		return false
	}
}
