package calculator

import (
	"regexp"
	"strconv"
	"strings"
)

var decimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?`)

type tokenKind int

const (
	end tokenKind = 256 + iota
	literal
	radical
	sqrtFunction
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
			if strings.HasPrefix(p.source[i:], "√") {
				return token{radical, i, i + len("√")}
			}
			if strings.HasPrefix(p.source[i:], "sqrt") {
				return token{sqrtFunction, i, i + len("sqrt")}
			}
			return token{tokenKind(c), i, i + 1}
		}
	}
	return token{end, p.offset, p.offset}
}

const powerPrecedence = 3

func precedence(op tokenKind) int {
	switch op {
	case '+', '-':
		return 1
	case '*', '/':
		return 2
	case '^':
		return powerPrecedence
	}
	return -1
}

func (p *parser) parse(min int) (expression, error) {
	first := p.peek()
	signed := first.kind == '+' || first.kind == '-'
	if signed {
		p.offset = first.stop
	}
	left, err := p.primaryWithPercent()
	if err != nil {
		return nil, err
	}
	if signed {
		// A leading sign includes the power chain. On the right of ^, the
		// higher minimum leaves the next power for the left-associative loop.
		left, err = p.binaryTail(left, max(min, powerPrecedence))
		if err != nil {
			return nil, err
		}
		left = unary{unaryOp(first.kind), left}
	}
	return p.binaryTail(left, min)
}

func (p *parser) primaryWithPercent() (expression, error) {
	t := p.peek()
	root := t.kind == radical || t.kind == sqrtFunction
	if root {
		p.offset = t.stop
		if t.kind == sqrtFunction && p.peek().kind != '(' {
			return nil, syntax(p.peek().start, "Expected '(' after sqrt.")
		}
	}
	operand, err := p.numberOrGroup()
	if err != nil {
		return nil, err
	}
	if root {
		operand = unary{squareRoot, operand}
	}
	if percent := p.peek(); percent.kind == '%' {
		p.offset = percent.stop
		operand = unary{'%', operand}
	}
	return operand, nil
}

func (p *parser) numberOrGroup() (expression, error) {
	t := p.peek()
	switch t.kind {
	case literal:
		text := p.source[t.start:t.stop]
		v, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, &Error{Kind: NumericOutOfRange, Message: "Number is outside the numeric range."}
		}
		p.offset = t.stop
		return decimalNumber(text, v), nil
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
		return v, nil
	default:
		return nil, syntax(t.start, "Expected an operand.")
	}
}

func (p *parser) binaryTail(left expression, min int) (expression, error) {
	for {
		op := p.peek()
		binding := precedence(op.kind)
		if binding < min {
			return left, nil
		}
		p.offset = op.stop
		right, err := p.parse(binding + 1)
		if err != nil {
			return nil, err
		}
		left = binary{binaryOp(op.kind), left, right}
	}
}
