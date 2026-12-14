package calculator

import (
	"errors"
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCalculate(t *testing.T) {
	cases := map[string]float64{
		"2+3*4": 14, "(2+3)*4": 20, "8/4*2": 4, "10-3-2": 5, "2--3": 5, "2-(-3)": 5,
		"-(-3)": 3, "+7": 7, "007": 7, " 2\t-\n -3 ": 5, "1E+3+1e-3": 1000.001,
		"1.25e2": 125, "1e-400": 0, "1e-300*1e-300": 0, "5e-324": math.SmallestNonzeroFloat64,
		"0.1+0.2": 0.3, "0.1+0.2-0.3": 0, "0.3-0.2": 0.1, "0.1*0.2": 0.02,
		"0.3/0.1": 3, "0.1+20%": 0.12, "1/3*3": 1, "1/1e-300": 1e300,
		"1.0000000000000002-1": 2e-16, "1/3": 1.0 / 3, "08+01": 9,
		"1" + strings.Repeat(" ", 1023): 1, strings.Repeat("(", 64) + "1" + strings.Repeat(")", 64): 1,
		strings.Repeat("1+", 511) + "1": 512,
		"-2^2":                          -4, "(-2)^2": 4, "2^-2": 0.25, "2^-2^2": 0.0625,
		"2^3^2": 64, "2^(3^2)": 512, "2*3^2": 18, "(-2)^3": -8,
		"0.1^2-0.01": 0, "0.2^3": 0.008, "(2/3)^(-3)": 3.375, "(-0.1)^3": -0.001,
		"(-1)^9007199254740993": -1, "2^(-1e100)": 0, "9^0.5": 3,
		"2^0": 1, "10^-400": 0, "2^1e+1": 1024, "4^50%": 2, "(2^10)%": 10.24,
		"10%": 0.1, "200*10%": 20, "200/10%": 2000, "200+10%": 220,
		"200-10%": 180, "200+(10%)": 220, "200+10%*2": 200.2, "200+(10*2)%": 240,
		"200+10%-10%": 198, "200+-10%": 180, "200+(-10)%": 180, "200+(-10%*1)": 199.9,
		"200+(10%/2)": 200.05, "(10%)%": 0.001, "0+10%": 0,
		"√9+7": 10, "√(9+7)": 4, "sqrt(9+7)": 4, "√9%": 0.03, "√(9%)": 0.3,
		"sqrt(0)": 0, "sqrt(-0)": 0, "√((-3)^2)": 3, "2*√9": 6, "2*sqrt (9)": 6,
		"sqrt(4/9)*3": 2, "sqrt(0.09)-0.3": 0, "sqrt(2)": math.Sqrt(2), "sqrt(1/2)": math.Sqrt(0.5),
		"√9" + strings.Repeat(" ", 1020):                             3,
		strings.Repeat("sqrt(", 64) + "√1" + strings.Repeat(")", 64): 1,
	}
	for expr, want := range cases {
		got, err := Calculate(expr)
		if err != nil || got != want {
			t.Errorf("%q: got %g, %v; want %g", expr, got, err, want)
		}
	}
	got, err := Calculate("-0")
	if err != nil || !math.Signbit(got) {
		t.Fatal("domain lost signed zero", err)
	}
	got, err = Calculate("2^10%")
	if err != nil || math.Abs(got-1.0717734625362931) > 1e-15 {
		t.Fatalf("fractional exponent: got %g, %v", got, err)
	}
}
func TestFailures(t *testing.T) {
	for _, c := range []struct {
		s   string
		k   ErrorKind
		pos int
	}{
		{"", InvalidExpression, 0}, {"2 +", InvalidExpression, 3}, {"2 + * 3", InvalidExpression, 4}, {"  💥", InvalidExpression, 2},
		{"1 2", InvalidExpression, 2}, {"1e -3", InvalidExpression, 1}, {"1e+", InvalidExpression, 1},
		{".5", InvalidExpression, 0}, {"5.", InvalidExpression, 1}, {"1,0", InvalidExpression, 1}, {"0xff", InvalidExpression, 1},
		{"2(3)", InvalidExpression, 1}, {"(2)(3)", InvalidExpression, 3}, {"--3", InvalidExpression, 1}, {"++3", InvalidExpression, 1}, {"+-3", InvalidExpression, 1}, {"-+3", InvalidExpression, 1},
		{"(2", InvalidExpression, 2}, {"2)", InvalidExpression, 1}, {"1/0 +", InvalidExpression, 5},
		{"1/(-0)", DivisionByZero, -1}, {"1/(1e-300*1e-300)", DivisionByZero, -1}, {"1e309", NumericOutOfRange, -1}, {"1e308*2*0", NumericOutOfRange, -1},
		{strings.Repeat("(", 65), ExpressionTooDeep, -1}, {strings.Repeat("é", 513), ExpressionTooLong, -1},
		{"0^0", MathError, -1}, {"(-0)^0", MathError, -1}, {"(2-2)^(3-3)", MathError, -1},
		{"(-8)^(1/3)", MathError, -1}, {"0^-2", DivisionByZero, -1}, {"10^400", NumericOutOfRange, -1},
		{"sqrt(-1)", MathError, -1}, {"√(-1)", MathError, -1}, {"√(-3)^2", MathError, -1},
		{"sqrt(1-2)", MathError, -1}, {"sqrt(1e308*1e308)", NumericOutOfRange, -1}, {"sqrt(1/0)", DivisionByZero, -1},
		{"1e308-200%", NumericOutOfRange, -1}, {"sqrt(-1", InvalidExpression, 7},
		{"(-2)^1.0000000000000001", MathError, -1}, {"2^1e100", NumericOutOfRange, -1},
		{"√", InvalidExpression, 3}, {"2√9", InvalidExpression, 1}, {"2sqrt(9)", InvalidExpression, 1},
		{"sqrt9", InvalidExpression, 4}, {"sqrt()", InvalidExpression, 5}, {"√-9", InvalidExpression, 3},
		{"10%%", InvalidExpression, 3}, {"%2", InvalidExpression, 0}, {"2^^3", InvalidExpression, 2},
		{"2^--3", InvalidExpression, 3}, {"2^", InvalidExpression, 2}, {"√9+💥", InvalidExpression, 5},
		{"√9" + strings.Repeat(" ", 1021), ExpressionTooLong, -1},
		{strings.Repeat("sqrt(", 64) + "√(1)" + strings.Repeat(")", 64), ExpressionTooDeep, -1},
	} {
		_, err := Calculate(c.s)
		var e *Error
		if !errors.As(err, &e) || e.Kind != c.k {
			t.Errorf("%q: %v", c.s, err)
			continue
		}
		p := -1
		if e.Position != nil {
			p = *e.Position
		}
		if p != c.pos {
			t.Errorf("%q: offset %d want %d", c.s, p, c.pos)
		}
	}
}
func FuzzCalculate(f *testing.F) {
	for _, s := range []string{"", "2+-3", "2+", "1e309", "é", "-0", "1/(2-2)", "√9+sqrt(2)", "2^-2^2", "200+-10%", "(10%)%"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		a, err := Calculate(s)
		b, again := Calculate(s)
		if math.Float64bits(a) != math.Float64bits(b) || (err == nil) != (again == nil) {
			t.Fatal("inconsistent result")
		}
		if math.IsNaN(a) || math.IsInf(a, 0) {
			t.Fatal("nonfinite")
		}
		if err != nil {
			var e *Error
			if !errors.As(err, &e) || err.Error() != again.Error() {
				t.Fatal(err)
			}
			if p := e.Position; p != nil && (*p < 0 || *p > len(s) || (utf8.ValidString(s) && !utf8.ValidString(s[:*p]))) {
				t.Fatal("invalid byte offset")
			}
		}
	})
}
