// Package calculator parses and evaluates finite binary64 expressions.
package calculator

import "math"

type ErrorKind int

const (
	InvalidExpression ErrorKind = iota + 1
	ExpressionTooLong
	ExpressionTooDeep
	DivisionByZero
	NumericOutOfRange
	MathError
)

type Error struct {
	Kind     ErrorKind
	Message  string
	Position *int
}

func (e *Error) Error() string         { return e.Message }
func syntax(pos int, msg string) error { return &Error{InvalidExpression, msg, &pos} }

type expression interface{ value() (float64, error) }
type number float64

func (n number) value() (float64, error) { return float64(n), nil }

type unaryOp rune

const squareRoot unaryOp = '√'

type binaryOp byte
type unary struct {
	op      unaryOp
	operand expression
}
type binary struct {
	op          binaryOp
	left, right expression
}

func (n unary) value() (float64, error) {
	v, err := n.operand.value()
	if err != nil {
		return 0, err
	}
	switch n.op {
	case '+':
		return v, nil
	case '-':
		return -v, nil
	case '%':
		return v / 100, nil
	case squareRoot:
		if v < 0 {
			return 0, &Error{Kind: MathError, Message: "Square root requires a nonnegative argument."}
		}
		return math.Sqrt(v), nil
	default:
		panic("invalid unary operator")
	}
}

func isPercentage(expr expression) bool {
	n, ok := expr.(unary)
	if !ok {
		return false
	}
	switch n.op {
	case '%':
		return true
	case '+', '-':
		return isPercentage(n.operand)
	default:
		return false
	}
}
func (n binary) value() (float64, error) {
	a, err := n.left.value()
	if err != nil {
		return 0, err
	}
	b, err := n.right.value()
	if err != nil {
		return 0, err
	}
	var result float64
	if (n.op == '+' || n.op == '-') && isPercentage(n.right) {
		b, err = finite(a * b)
		if err != nil {
			return 0, err
		}
	}
	switch n.op {
	case '+':
		result = a + b
	case '-':
		result = a - b
	case '*':
		result = a * b
	case '/':
		if b == 0 {
			return 0, &Error{Kind: DivisionByZero, Message: "Cannot divide by zero."}
		}
		result = a / b
	case '^':
		switch {
		case a == 0 && b == 0:
			return 0, &Error{Kind: MathError, Message: "Zero raised to zero is undefined."}
		case a == 0 && b < 0:
			return 0, &Error{Kind: DivisionByZero, Message: "Cannot raise zero to a negative power."}
		case a < 0 && b != math.Trunc(b):
			return 0, &Error{Kind: MathError, Message: "A negative base requires an integer exponent."}
		}
		result = math.Pow(a, b)
	default:
		panic("invalid binary operator")
	}
	return finite(result)
}

func finite(result float64) (float64, error) {
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, &Error{Kind: NumericOutOfRange, Message: "Result is outside the numeric range."}
	}
	return result, nil
}

func Calculate(source string) (float64, error) {
	if len(source) > 1024 {
		return 0, &Error{Kind: ExpressionTooLong, Message: "Expression exceeds 1,024 bytes."}
	}
	p := parser{source: source}
	tree, err := p.parse(0)
	if err != nil {
		return 0, err
	}
	if p.peek().kind != end {
		return 0, syntax(p.peek().start, "Unexpected input after the expression.")
	}
	return tree.value()
}
