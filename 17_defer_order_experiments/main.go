// Interactive experiments: understand exactly when and in what order
// defers run across different scenarios.
package main

import "fmt"

// Experiment 1: Multiple returns — defer still fires.
func multiReturn(n int) string {
	defer fmt.Println("  defer fired in multiReturn")
	if n < 0 {
		return "negative"
	}
	if n == 0 {
		return "zero"
	}
	return "positive"
}

// Experiment 2: defer inside if — only registered if condition is true.
func conditionalDefer(register bool) {
	if register {
		defer fmt.Println("  conditional defer (registered)")
	}
	fmt.Println("  function body")
}

// Experiment 3: defer + panic — defer still fires.
func deferPanic() {
	defer fmt.Println("  defer before panic (still fires)")
	defer fmt.Println("  second defer (fires first due to LIFO)")
	panic("demo panic")
}

// Experiment 4: Nested function scopes — defer in inner func fires at inner return.
func nestedDefers() {
	defer fmt.Println("  outer defer")
	fmt.Println("  outer start")
	func() {
		defer fmt.Println("  inner defer")
		fmt.Println("  inner start")
	}() // inner defer fires HERE (when inner func returns)
	fmt.Println("  outer end") // then outer continues
}

// Experiment 5: defer with method calls.
type Logger struct{ prefix string }

func (l Logger) Log(msg string) {
	fmt.Printf("  [%s] %s\n", l.prefix, msg)
}

func methodDefer() {
	log := Logger{"TRACE"}
	defer log.Log("method defer (log captured by value at defer time)")
	log.prefix = "CHANGED"
	log.Log("function body — log.prefix is now CHANGED")
}

func main() {
	fmt.Println("=== Defer order and timing experiments ===")

	fmt.Println("\n-- Experiment 1: multiple return paths --")
	for _, n := range []int{-1, 0, 1} {
		fmt.Printf("  multiReturn(%d) = %q\n", n, multiReturn(n))
	}

	fmt.Println("\n-- Experiment 2: conditional defer --")
	conditionalDefer(true)
	conditionalDefer(false)

	fmt.Println("\n-- Experiment 3: defer + panic --")
	func() {
		defer func() { recover() }()
		deferPanic()
	}()

	fmt.Println("\n-- Experiment 4: nested function scopes --")
	nestedDefers()

	fmt.Println("\n-- Experiment 5: method defer (receiver captured by value) --")
	methodDefer()
}
