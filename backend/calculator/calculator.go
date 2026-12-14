// Package calculator parses and evaluates arithmetic expressions.
package calculator

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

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

type expression interface{ value() (number, error) }

// Keep fractions between arithmetic steps and a float for range checks,
// scientific operations and the public result.
type number struct {
	exact *big.Rat
	f     float64
}

func (n number) value() (number, error) { return n, nil }

func decimalNumber(text string, f float64) number {
	if f == 0 {
		return number{new(big.Rat), f}
	}
	// Rat.SetString otherwise treats leading-zero integers as octal.
	if !strings.ContainsAny(text, ".eE") {
		text += ".0"
	}
	r, ok := new(big.Rat).SetString(text)
	if !ok {
		panic("invalid decimal after literal validation")
	}
	return number{r, f}
}

func checked(r *big.Rat) (number, error) {
	f, _ := r.Float64()
	if math.IsInf(f, 0) {
		return number{}, overflow()
	}
	if f == 0 {
		return decimalNumber("0", f), nil
	}
	return number{r, f}, nil
}

func scientific(f float64) (number, error) {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return number{}, overflow()
	}
	return decimalNumber(strconv.FormatFloat(f, 'g', -1, 64), f), nil
}

func overflow() error {
	return &Error{Kind: NumericOutOfRange, Message: "Result is outside the numeric range."}
}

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

func integerRoot(x *big.Int) (*big.Int, bool) {
	root := new(big.Int).Sqrt(x)
	return root, new(big.Int).Mul(root, root).Cmp(x) == 0
}

func (n unary) value() (number, error) {
	v, err := n.operand.value()
	if err != nil {
		return number{}, err
	}
	switch n.op {
	case '+':
		return v, nil
	case '-':
		return number{new(big.Rat).Neg(v.exact), -v.f}, nil
	case '%':
		return checked(new(big.Rat).Quo(v.exact, big.NewRat(100, 1)))
	case squareRoot:
		if v.f < 0 {
			return number{}, &Error{Kind: MathError, Message: "Square root requires a nonnegative argument."}
		}
		if v.f == 0 {
			return v, nil
		}
		num, numExact := integerRoot(v.exact.Num())
		den, denExact := integerRoot(v.exact.Denom())
		if numExact && denExact {
			return checked(new(big.Rat).SetFrac(num, den))
		}
		return scientific(math.Sqrt(v.f))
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
func (n binary) value() (number, error) {
	a, err := n.left.value()
	if err != nil {
		return number{}, err
	}
	b, err := n.right.value()
	if err != nil {
		return number{}, err
	}
	result := new(big.Rat)
	if (n.op == '+' || n.op == '-') && isPercentage(n.right) {
		b, err = checked(new(big.Rat).Mul(a.exact, b.exact))
		if err != nil {
			return number{}, err
		}
	}
	switch n.op {
	case '+':
		result.Add(a.exact, b.exact)
	case '-':
		result.Sub(a.exact, b.exact)
	case '*':
		result.Mul(a.exact, b.exact)
	case '/':
		if b.f == 0 {
			return number{}, &Error{Kind: DivisionByZero, Message: "Cannot divide by zero."}
		}
		result.Quo(a.exact, b.exact)
	case '^':
		switch {
		case a.f == 0 && b.f == 0:
			return number{}, &Error{Kind: MathError, Message: "Zero raised to zero is undefined."}
		case a.f == 0 && b.f < 0:
			return number{}, &Error{Kind: DivisionByZero, Message: "Cannot raise zero to a negative power."}
		case b.exact.IsInt():
			return integerPower(a, b)
		case a.f < 0:
			return number{}, &Error{Kind: MathError, Message: "A negative base requires an integer exponent."}
		}
		return scientific(math.Pow(a.f, b.f))
	default:
		panic("invalid binary operator")
	}
	return checked(result)
}

func integerPower(base, exponent number) (number, error) {
	num, den := base.exact.Num(), base.exact.Denom()
	e := new(big.Int).Abs(exponent.exact.Num())
	// Bound each integer before allocating the powers.
	const maxBits = 16384
	maxExponent := maxBits / max(num.BitLen(), den.BitLen())
	if !e.IsInt64() || e.Int64() > int64(maxExponent) {
		f := math.Pow(math.Abs(base.f), exponent.f)
		if base.f < 0 && e.Bit(0) == 1 {
			f = -f
		}
		return scientific(f)
	}
	if exponent.f < 0 {
		num, den = den, num
	}
	num = new(big.Int).Exp(num, e, nil)
	den = new(big.Int).Exp(den, e, nil)
	return checked(new(big.Rat).SetFrac(num, den))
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
	result, err := tree.value()
	return result.f, err
}
