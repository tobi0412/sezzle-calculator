package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"calculatorapp/calculator"
)

type issue struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Position *int   `json:"position,omitempty"`
}

func Handler(calculate func(string) (float64, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		send := func(status int, body any) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			if r.Method != "HEAD" {
				json.NewEncoder(w).Encode(body)
			}
		}
		fail := func(status int, code, msg string, pos *int) {
			send(status, struct {
				Error issue `json:"error"`
			}{issue{code, msg, pos}})
		}
		if r.URL.Path != "/api/calculations" {
			fail(404, "NOT_FOUND", "Unknown API route.", nil)
			return
		}
		if r.Method != "POST" {
			w.Header().Set("Allow", "POST")
			fail(405, "METHOD_NOT_ALLOWED", "Use POST for calculations.", nil)
			return
		}
		media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		charset, hasCharset := params["charset"]
		if err != nil || media != "application/json" || (hasCharset && !strings.EqualFold(charset, "utf-8")) {
			fail(415, "UNSUPPORTED_MEDIA_TYPE", "Use application/json with UTF-8.", nil)
			return
		}
		const limit = 16 * 1024
		body, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
		if len(body) > limit {
			fail(413, "REQUEST_TOO_LARGE", "Request exceeds 16 KiB.", nil)
			return
		}
		expr, valid := decodeExpression(body)
		if err != nil || !valid {
			fail(400, "INVALID_REQUEST", "Expected one JSON object with a single expression string.", nil)
			return
		}
		v, err := calculate(expr)
		if err != nil {
			var e *calculator.Error
			if errors.As(err, &e) && e != nil {
				if code, ok := codes[e.Kind]; ok {
					var pos *int
					if e.Kind == calculator.InvalidExpression {
						pos = e.Position
					}
					fail(422, code, e.Message, pos)
					return
				}
			}
			fail(500, "INTERNAL_ERROR", "Calculation failed unexpectedly.", nil)
			return
		}
		if v == 0 {
			v = 0
		}
		send(200, struct {
			Result float64 `json:"result"`
		}{v})
	})
}

var codes = map[calculator.ErrorKind]string{
	calculator.InvalidExpression: "INVALID_EXPRESSION",
	calculator.ExpressionTooLong: "EXPRESSION_TOO_LONG",
	calculator.ExpressionTooDeep: "EXPRESSION_TOO_DEEP",
	calculator.DivisionByZero:    "DIVISION_BY_ZERO",
	calculator.NumericOutOfRange: "NUMERIC_OUT_OF_RANGE",
	calculator.MathError:         "MATH_ERROR",
}

func decodeExpression(body []byte) (string, bool) {
	if !utf8.Valid(body) {
		return "", false
	}
	d := json.NewDecoder(bytes.NewReader(body))
	open, err := d.Token()
	if err != nil || open != json.Delim('{') {
		return "", false
	}
	key, err := d.Token()
	if err != nil || key != "expression" {
		return "", false
	}
	token, err := d.Token()
	s, ok := token.(string)
	if err != nil || !ok {
		return "", false
	}
	close, err := d.Token()
	if err != nil || close != json.Delim('}') {
		return "", false
	}
	_, err = d.Token()
	return s, err == io.EOF
}
