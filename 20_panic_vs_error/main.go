// When to panic vs when to return an error.
// This is one of Go's most important design decisions.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// ---- Return errors: runtime conditions the caller can handle ----

func readConfig(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("readConfig: %w", err)
	}
	_ = data
	return map[string]string{"key": "value"}, nil
}

func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port out of range: %d", n)
	}
	return n, nil
}

// ---- Panic: programmer errors, impossible states, bad API usage ----

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() T {
	if len(s.items) == 0 {
		// Programmer error: caller should not Pop an empty stack.
		panic("Pop called on empty stack")
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v
}

func (s *Stack[T]) Len() int { return len(s.items) }

// ---- Decision guide ----

func guide() {
	fmt.Println("When to return an error:")
	fmt.Println("  - File not found, network timeout, DB error")
	fmt.Println("  - Invalid user input")
	fmt.Println("  - Any condition a reasonable caller might handle")
	fmt.Println()
	fmt.Println("When to panic:")
	fmt.Println("  - Invariant violation (Pop empty stack, index<0)")
	fmt.Println("  - init()-time configuration errors (bad regex, missing required env)")
	fmt.Println("  - Unrecoverable state (corrupt data structure)")
	fmt.Println("  - Must* pattern (MustCompile, Must)")
	fmt.Println()
	fmt.Println("Rules of thumb:")
	fmt.Println("  1. Library code should almost never panic (use errors)")
	fmt.Println("  2. main() and init() may panic for fatal configuration errors")
	fmt.Println("  3. Panic across package boundaries is almost always wrong")
	fmt.Println("  4. If the user of your API can cause it: return error")
	fmt.Println("  5. If only a bug in YOUR code can cause it: panic is OK")
}

func main() {
	fmt.Println("=== Panic vs error: when to use each ===\n")

	fmt.Println("-- Return error (runtime condition) --")
	_, err := readConfig("/nonexistent/config.yaml")
	fmt.Println("readConfig error:", errors.Is(err, os.ErrNotExist))

	for _, port := range []string{"8080", "99999", "abc", "0"} {
		n, err := parsePort(port)
		if err != nil {
			fmt.Printf("  parsePort(%q): %v\n", port, err)
		} else {
			fmt.Printf("  parsePort(%q): %d OK\n", port, n)
		}
	}

	fmt.Println("\n-- Panic (programmer error) --")
	s := &Stack[int]{}
	s.Push(10)
	s.Push(20)
	fmt.Println("  popped:", s.Pop())
	fmt.Println("  popped:", s.Pop())

	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("  pop empty stack panicked:", r)
			}
		}()
		s.Pop() // empty stack — programmer error
	}()

	fmt.Println()
	guide()
}
