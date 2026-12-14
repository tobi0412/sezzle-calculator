package calculator

import (
	"regexp"
	"strconv"
)

var decimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?`)

type tokenKind int

const (
	end tokenKind = 256 + iota
	literal
)

type token struct {
	kind        tokenKind
	start, stop int
}
type parser struct {
	source        string
	offset, depth int
}

func (p *parser) peek() token {
	for p.offset < len(p.source) {
		i := p.offset
		switch c := p.source[i]; c {
		case ' ', '\t', '\n', '\r':
			p.offset++
		default:
			if c >= '0' && c <= '9' {
				m := decimal.FindStringIndex(p.source[i:])
				return token{literal, i, i + m[1]}
			}
			return token{tokenKind(c), i, i + 1}
		}
	}
	return token{end, p.offset, p.offset}
}
func precedence(op tokenKind) int {
	switch op {
	case '+', '-':
		return 1
	case '*', '/':
		return 2
	}
	return -1
}
func (p *parser) parse(min int) (expression, error) {
	t := p.peek()
	var sign unaryOp
	if t.kind == '+' || t.kind == '-' {
		sign = unaryOp(t.kind)
		p.offset = t.stop
		t = p.peek()
	}
	var left expression
	switch t.kind {
	case literal:
		v, err := strconv.ParseFloat(p.source[t.start:t.stop], 64)
		if err != nil {
			return nil, &Error{Kind: NumericOutOfRange, Message: "Number is outside the numeric range."}
		}
		left = number(v)
		p.offset = t.stop
	case '(':
		if p.depth == 64 {
			return nil, &Error{Kind: ExpressionTooDeep, Message: "Parentheses exceed 64 levels."}
		}
		p.depth++
		p.offset = t.stop
		v, err := p.parse(0)
		if err != nil {
			return nil, err
		}
		close := p.peek()
		if close.kind != ')' {
			return nil, syntax(close.start, "Expected a closing parenthesis.")
		}
		p.depth--
		p.offset = close.stop
		left = v
	default:
		return nil, syntax(t.start, "Expected a number or opening parenthesis.")
	}
	if sign != 0 {
		left = unary{sign, left}
	}
	for {
		op := p.peek()
		power := precedence(op.kind)
		if power < min {
			return left, nil
		}
		p.offset = op.stop
		right, err := p.parse(power + 1)
		if err != nil {
			return nil, err
		}
		left = binary{binaryOp(op.kind), left, right}
	}
}
