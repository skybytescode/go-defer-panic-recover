// Using panic/recover as non-local exit from a state machine or recursive parser.
// This is a legitimate Go idiom (used by encoding/json, go/parser, etc.)
package main

import (
	"fmt"
	"strings"
)

// JSON-like token types
type TokenType int

const (
	TokLBrace TokenType = iota
	TokRBrace
	TokLBracket
	TokRBracket
	TokColon
	TokComma
	TokString
	TokNumber
	TokBool
	TokNull
	TokEOF
	TokError
)

type Token struct {
	Type  TokenType
	Value string
}

type ParseErr struct{ msg string }

func (e ParseErr) Error() string { return e.msg }

func parseJSON(input string) (result interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			if pe, ok := r.(ParseErr); ok {
				err = pe
			} else {
				err = fmt.Errorf("unexpected: %v", r)
			}
		}
	}()

	input = strings.TrimSpace(input)
	result, _ = parseValue(input, 0)
	return
}

func parseValue(s string, pos int) (interface{}, int) {
	if pos >= len(s) {
		panic(ParseErr{"unexpected end of input"})
	}
	switch s[pos] {
	case '{':
		return parseObject(s, pos)
	case '[':
		return parseArray(s, pos)
	case '"':
		return parseString(s, pos)
	case 't':
		if pos+4 <= len(s) && s[pos:pos+4] == "true" {
			return true, pos + 4
		}
	case 'f':
		if pos+5 <= len(s) && s[pos:pos+5] == "false" {
			return false, pos + 5
		}
	case 'n':
		if pos+4 <= len(s) && s[pos:pos+4] == "null" {
			return nil, pos + 4
		}
	}
	// Try number
	if (s[pos] >= '0' && s[pos] <= '9') || s[pos] == '-' {
		end := pos
		if s[end] == '-' {
			end++
		}
		for end < len(s) && s[end] >= '0' && s[end] <= '9' {
			end++
		}
		return s[pos:end], end
	}
	panic(ParseErr{fmt.Sprintf("unexpected character %q at pos %d", s[pos], pos)})
}

func parseString(s string, pos int) (string, int) {
	if s[pos] != '"' {
		panic(ParseErr{"expected '\"'"})
	}
	pos++
	var result strings.Builder
	for pos < len(s) {
		if s[pos] == '"' {
			return result.String(), pos + 1
		}
		result.WriteByte(s[pos])
		pos++
	}
	panic(ParseErr{"unterminated string"})
}

func skipWhitespace(s string, pos int) int {
	for pos < len(s) && (s[pos] == ' ' || s[pos] == '\n' || s[pos] == '\t') {
		pos++
	}
	return pos
}

func parseArray(s string, pos int) ([]interface{}, int) {
	pos++ // skip [
	var result []interface{}
	pos = skipWhitespace(s, pos)
	if pos < len(s) && s[pos] == ']' {
		return result, pos + 1
	}
	for {
		pos = skipWhitespace(s, pos)
		v, newPos := parseValue(s, pos)
		result = append(result, v)
		pos = skipWhitespace(s, newPos)
		if pos >= len(s) {
			panic(ParseErr{"expected ']'"})
		}
		if s[pos] == ']' {
			return result, pos + 1
		}
		if s[pos] != ',' {
			panic(ParseErr{fmt.Sprintf("expected ',' got %q", s[pos:])})
		}
		pos++
	}
}

func parseObject(s string, pos int) (map[string]interface{}, int) {
	pos++ // skip {
	result := make(map[string]interface{})
	pos = skipWhitespace(s, pos)
	if pos < len(s) && s[pos] == '}' {
		return result, pos + 1
	}
	for {
		pos = skipWhitespace(s, pos)
		key, newPos := parseString(s, pos)
		pos = skipWhitespace(s, newPos)
		if pos >= len(s) || s[pos] != ':' {
			panic(ParseErr{"expected ':'"})
		}
		pos++
		pos = skipWhitespace(s, pos)
		val, newPos2 := parseValue(s, pos)
		result[key] = val
		pos = skipWhitespace(s, newPos2)
		if pos >= len(s) {
			panic(ParseErr{"expected '}'"})
		}
		if s[pos] == '}' {
			return result, pos + 1
		}
		if s[pos] != ',' {
			panic(ParseErr{fmt.Sprintf("expected ',' got %q", s[pos:])})
		}
		pos++
	}
}

func main() {
	fmt.Println("=== Panic/recover as non-local exit in recursive parser ===")
	fmt.Println("Internal panics are caught and converted to errors externally.")
	fmt.Println()

	cases := []string{
		`true`,
		`false`,
		`null`,
		`"hello"`,
		`[1, 2, 3]`,
		`{"name": "Alice", "active": true}`,
		`{"arr": [1, 2, 3], "nested": {"x": "y"}}`,
		`{bad}`,
		`"unterminated`,
	}

	for _, c := range cases {
		result, err := parseJSON(c)
		if err != nil {
			fmt.Printf("  %-45s -> ERROR: %v\n", c, err)
		} else {
			fmt.Printf("  %-45s -> %v\n", c, result)
		}
	}
}
