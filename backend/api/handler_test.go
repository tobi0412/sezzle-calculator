package api

import (
	"calculatorapp/calculator"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func invoke(h http.Handler, method, path, media, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if media != "" {
		req.Header.Set("Content-Type", media)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
func checkError(t *testing.T, r *httptest.ResponseRecorder, status int, code string) issue {
	t.Helper()
	var envelope struct{ Error issue }
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil || r.Code != status || envelope.Error.Code != code || envelope.Error.Message == "" || r.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response %d %s", r.Code, r.Body.String())
	}
	return envelope.Error
}
func TestInvalidTransportSkipsCalculation(t *testing.T) {
	h := Handler(func(string) (float64, error) { t.Fatal("invalid request reached calculation"); return 0, nil })
	const path = "/api/calculations"
	for _, c := range []struct {
		m, p, ct, body string
		status         int
		code           string
	}{
		{"GET", "/api/missing", "", "", 404, "NOT_FOUND"}, {"GET", path, "", "", 405, "METHOD_NOT_ALLOWED"},
		{"POST", path, "", strings.Repeat("x", 16385), 415, "UNSUPPORTED_MEDIA_TYPE"}, {"POST", path, "application/json; charset=latin1", "", 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"POST", path, "application/json", strings.Repeat("x", 16385), 413, "REQUEST_TOO_LARGE"},
	} {
		r := invoke(h, c.m, c.p, c.ct, c.body)
		checkError(t, r, c.status, c.code)
		if r.Code == 405 && r.Header().Get("Allow") != "POST" {
			t.Fatal("missing Allow")
		}
	}
	for _, body := range []string{`[]`, `null`, `{}`, `{"Expression":"1"}`, `{"expression":null}`, `{"expression":1}`, `{"expression":"1","extra":0}`, `{"expression":"1","\u0065xpression":"2"}`, `{"expression":"1"} {}`, `{"expression":"1"}!`, `{"expression":`, strings.Repeat(" ", 16384)} {
		checkError(t, invoke(h, "POST", path, "application/json", body), 400, "INVALID_REQUEST")
	}
	r := invoke(h, "HEAD", path, "", "")
	if r.Code != 405 || r.Body.Len() != 0 || r.Header().Get("Allow") != "POST" {
		t.Fatal(r)
	}
}
func TestMappings(t *testing.T) {
	for kind, code := range map[calculator.ErrorKind]string{
		calculator.InvalidExpression: "INVALID_EXPRESSION",
		calculator.ExpressionTooLong: "EXPRESSION_TOO_LONG",
		calculator.ExpressionTooDeep: "EXPRESSION_TOO_DEEP",
		calculator.DivisionByZero:    "DIVISION_BY_ZERO",
		calculator.NumericOutOfRange: "NUMERIC_OUT_OF_RANGE",
		calculator.MathError:         "MATH_ERROR",
	} {
		pos := 0
		calls := 0
		h := Handler(func(s string) (float64, error) {
			calls++
			if s != " 1 + 💥 " {
				t.Fatal("changed expression", s)
			}
			return 0, &calculator.Error{Kind: kind, Message: "arbitrary wording", Position: &pos}
		})
		r := invoke(h, "POST", "/api/calculations", "Application/JSON; charset=UTF-8", `{"expression":" 1\u0020+ 💥 "}`)
		e := checkError(t, r, 422, code)
		if calls != 1 || (e.Position != nil) != (kind == calculator.InvalidExpression) || (e.Position != nil && *e.Position != 0) {
			t.Fatal(e)
		}
	}
	for _, err := range []error{errors.New("private"), &calculator.Error{Kind: 99, Message: "private"}} {
		r := invoke(Handler(func(string) (float64, error) { return 0, err }), "POST", "/api/calculations", "application/json", `{"expression":""}`)
		checkError(t, r, 500, "INTERNAL_ERROR")
		if strings.Contains(r.Body.String(), "private") {
			t.Fatal("leaked message")
		}
	}
}
func TestZeroSuccess(t *testing.T) {
	body := `{"expression":"-0"}`
	body += strings.Repeat(" ", 16384-len(body))
	r := invoke(Handler(func(string) (float64, error) { return math.Copysign(0, -1), nil }), "POST", "/api/calculations", "application/json", body)
	var data struct{ Result json.RawMessage }
	if json.Unmarshal(r.Body.Bytes(), &data) != nil || r.Code != 200 || string(data.Result) != "0" {
		t.Fatal(r.Body.String())
	}
}
func TestCalculatorIntegration(t *testing.T) {
	h := Handler(calculator.Calculate)
	for _, c := range []struct {
		expr   string
		status int
		code   string
	}{{"2+3*4", 200, ""}, {"2 +", 422, "INVALID_EXPRESSION"}, {"1/0", 422, "DIVISION_BY_ZERO"}, {"√(-1)", 422, "MATH_ERROR"}, {strings.Repeat("1", 1025), 422, "EXPRESSION_TOO_LONG"}} {
		body, _ := json.Marshal(map[string]string{"expression": c.expr})
		r := invoke(h, "POST", "/api/calculations", "application/json", string(body))
		if c.status == 200 {
			if r.Code != 200 || strings.TrimSpace(r.Body.String()) != `{"result":14}` {
				t.Fatal(r.Body.String())
			}
		} else {
			e := checkError(t, r, c.status, c.code)
			if c.expr == "2 +" && (e.Position == nil || *e.Position != 3) {
				t.Fatal(e)
			}
		}
	}
}

func TestDecimalSum(t *testing.T) {
	r := invoke(Handler(calculator.Calculate), "POST", "/api/calculations", "application/json", `{"expression":"0.1+0.2"}`)
	if r.Code != http.StatusOK || strings.TrimSpace(r.Body.String()) != `{"result":0.3}` {
		t.Fatalf("unexpected response %d %s", r.Code, r.Body.String())
	}
}
