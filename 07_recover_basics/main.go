// Recover captures a panicking value and resumes normal execution.
// It is ONLY useful inside a deferred function.
package main

import (
	"errors"
	"fmt"
)

// recover() outside a defer does nothing.
func recoverOutsideDefer() {
	r := recover() // always nil here
	fmt.Println("recover() outside defer:", r)
}

// recover() inside a defer — the correct usage.
func safeCall(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			switch v := r.(type) {
			case error:
				err = v
			case string:
				err = errors.New(v)
			default:
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()
	fn()
	return nil
}

// recover() in wrong place: a nested non-deferred function.
func recoverInHelper() {
	// This WILL NOT catch the panic from the calling goroutine.
	// recover() in a non-deferred call returns nil.
	if r := recover(); r != nil {
		fmt.Println("recovered:", r) // never runs
	}
}

func mustPositive(n int) int {
	if n <= 0 {
		panic(fmt.Sprintf("expected positive, got %d", n))
	}
	return n
}

func main() {
	fmt.Println("=== Recover basics ===")

	fmt.Println("\n-- recover() outside defer (always nil) --")
	recoverOutsideDefer()

	fmt.Println("\n-- recover() inside defer (correct) --")
	err := safeCall(func() { mustPositive(-5) })
	fmt.Println("caught:", err)

	err2 := safeCall(func() { fmt.Println("result:", mustPositive(10)) })
	fmt.Println("no panic:", err2)

	fmt.Println("\n-- recover() only catches panics in the SAME goroutine --")
	fmt.Println("  A panic in goroutine B cannot be recovered in goroutine A.")
	fmt.Println("  Each goroutine must recover its own panics.")

	fmt.Println("\n-- recover() returns nil during normal execution --")
	func() {
		defer func() {
			r := recover()
			fmt.Println("recover() with no panic:", r)
		}()
		// no panic
	}()
}
