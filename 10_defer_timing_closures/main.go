// Deep dive: defer timing, closures, and common gotchas.
package main

import "fmt"

// Gotcha 1: defer in a loop — all defer at function scope, not loop scope.
func deferInLoop() {
	fmt.Println("-- deferInLoop: ALL defers fire at function return, not loop end --")
	for i := 0; i < 3; i++ {
		defer fmt.Printf("  deferred i=%d\n", i) // fires on return, LIFO
	}
	fmt.Println("  loop body done")
}

// Fix: wrap in an immediately-invoked function.
func deferInLoopFixed() {
	fmt.Println("-- deferInLoopFixed: wrap in IIFE to scope cleanup per iteration --")
	for i := 0; i < 3; i++ {
		func(n int) {
			defer fmt.Printf("  scoped cleanup n=%d\n", n) // fires at end of IIFE
			fmt.Printf("  processing n=%d\n", n)
		}(i)
	}
}

// Gotcha 2: defer + closure captures loop variable by reference.
func closureCapture() {
	fmt.Println("-- closureCapture: closure captures i by reference --")
	for i := 0; i < 3; i++ {
		// BUG: all deferred closures see the final value of i (3 in Go <1.22)
		// In Go 1.22+ loop variables are per-iteration. This shows the fix.
		i := i // shadow i with a per-iteration copy
		defer func() { fmt.Printf("  i=%d\n", i) }()
	}
}

// Gotcha 3: defer with method on nil pointer.
type Resource struct{ name string }

func (r *Resource) Close() {
	if r == nil {
		fmt.Println("  Close() called on nil Resource (safe)")
		return
	}
	fmt.Println("  Closing", r.name)
}

func nilPointerDefer() {
	fmt.Println("-- nilPointerDefer: nil-safe method works with defer --")
	var r *Resource
	defer r.Close() // safe if Close handles nil receiver
}

// Gotcha 4: Returning from deferred functions.
func deferReturn() (result string) {
	defer func() {
		result = "overridden by defer"
	}()
	return "original"
}

func main() {
	fmt.Println("=== Defer timing, closures, and gotchas ===\n")

	deferInLoop()
	fmt.Println()
	deferInLoopFixed()
	fmt.Println()
	closureCapture()
	fmt.Println()
	nilPointerDefer()
	fmt.Println()

	fmt.Println("-- deferReturn (named return overridden by defer) --")
	fmt.Println("  result:", deferReturn())
}
