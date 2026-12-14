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
		"0.1+0.2": 0.30000000000000004, "1/3*3": 1, "1/1e-300": 9.999999999999999e299,
		"1" + strings.Repeat(" ", 1023): 1, strings.Repeat("(", 64) + "1" + strings.Repeat(")", 64): 1,
		strings.Repeat("1+", 511) + "1": 512,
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
	for _, s := range []string{"", "2+-3", "2+", "1e309", "é", "-0", "1/(2-2)"} {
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
