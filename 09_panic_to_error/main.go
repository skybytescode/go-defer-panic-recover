// Library pattern: use panic internally, expose only error values externally.
// This is how encoding/json, text/template, and other stdlib packages work.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Internal sentinel for our parser
type parseError struct {
	pos int
	msg string
}

func (e *parseError) Error() string {
	return fmt.Sprintf("parse error at position %d: %s", e.pos, e.msg)
}

// Internal panic-based parsing (simpler recursive code)
func parseNumber(s string, pos int) (int, int) {
	start := pos
	for pos < len(s) && s[pos] >= '0' && s[pos] <= '9' {
		pos++
	}
	if pos == start {
		panic(&parseError{pos, fmt.Sprintf("expected digit, got %q", s[pos:])})
	}
	n, _ := strconv.Atoi(s[start:pos])
	return n, pos
}

func parseExpression(s string) (result int) {
	pos := 0
	result, pos = parseNumber(s, pos)
	for pos < len(s) {
		op := s[pos]
		if op != '+' && op != '-' {
			panic(&parseError{pos, fmt.Sprintf("expected +/-, got %q", string(op))})
		}
		pos++
		right, newPos := parseNumber(s, pos)
		pos = newPos
		if op == '+' {
			result += right
		} else {
			result -= right
		}
	}
	return
}

// Public API: converts internal panics to errors.
func Evaluate(expr string) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			var pe *parseError
			if errors.As(fmt.Errorf("%v", r), &pe) {
				err = r.(*parseError)
			} else {
				err = fmt.Errorf("unexpected panic: %v", r)
			}
		}
	}()
	result = parseExpression(expr)
	return
}

func main() {
	fmt.Println("=== Panic-to-error: library internal pattern ===")
	fmt.Println("Internally panics; externally returns errors.")
	fmt.Println()

	cases := []string{
		"1+2+3",
		"10-3+5",
		"42",
		"1+",
		"abc",
		"1+2x3",
	}

	for _, expr := range cases {
		result, err := Evaluate(expr)
		if err != nil {
			fmt.Printf("  %-12s -> ERROR: %v\n", expr, err)
		} else {
			fmt.Printf("  %-12s -> %d\n", expr, result)
		}
	}
}
