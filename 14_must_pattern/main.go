// The Must* pattern: use panic for programmer errors (not user errors).
// Examples: regexp.MustCompile, template.Must, sql.Open at init time.
package main

import (
	"fmt"
	"regexp"
	"strconv"
)

// Generic Must helper (Go 1.18+)
func Must[T any](v T, err error) T {
	if err != nil {
		panic(fmt.Sprintf("Must: %v", err))
	}
	return v
}

// MustInt parses a string as int or panics.
func MustInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("MustInt(%q): %v", s, err))
	}
	return n
}

// Package-level initialization — panic here means programmer error,
// not a runtime condition.
var (
	emailRe    = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func validateEmail(s string) bool { return emailRe.MatchString(s) }
func validateColor(s string) bool { return hexColorRe.MatchString(s) }

// Safe version of Must for when you want to handle errors.
func Try[T any](v T, err error) (T, error) { return v, err }

func main() {
	fmt.Println("=== Must* pattern: panics for programmer errors ===")

	fmt.Println("\n-- regexp.MustCompile (stdlib example) --")
	for _, email := range []string{"user@example.com", "bad-email", "a@b.co"} {
		fmt.Printf("  %-25s valid=%v\n", email, validateEmail(email))
	}
	for _, color := range []string{"#ff0000", "#FFF", "red", "#aabbcc"} {
		fmt.Printf("  %-10s valid=%v\n", color, validateColor(color))
	}

	fmt.Println("\n-- Generic Must[T] --")
	fmt.Println("  MustInt('42'):", Must(strconv.Atoi("42")))

	// Demonstrate Must panics on error
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("  Must panicked:", r)
			}
		}()
		Must(strconv.Atoi("not-a-number"))
	}()

	fmt.Println("\n-- When to use Must vs error return --")
	fmt.Println("  Must: initialization time, programmer errors, invalid config")
	fmt.Println("  error: runtime conditions, user input, network, file I/O")
	fmt.Println()
	fmt.Println("  Rule of thumb:")
	fmt.Println("    If the caller can reasonably handle the failure -> return error")
	fmt.Println("    If failure means a bug in the program -> panic (Must)")
}
