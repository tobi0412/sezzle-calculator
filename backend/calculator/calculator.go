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

type unaryOp byte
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
	if n.op == '-' {
		v = -v
	}
	return v, err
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
	default:
		panic("invalid binary operator")
	}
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
