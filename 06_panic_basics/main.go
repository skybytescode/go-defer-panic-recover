// Panic stops normal execution, runs deferred functions,
// then propagates up the call stack.
package main

import "fmt"

func level3() {
	fmt.Println("level3: about to panic")
	panic("something went terribly wrong")
	fmt.Println("level3: never reached") //nolint:govet
}

func level2() {
	defer fmt.Println("level2: deferred (runs during panic unwind)")
	fmt.Println("level2: calling level3")
	level3()
	fmt.Println("level2: never reached")
}

func level1() {
	defer fmt.Println("level1: deferred (runs during panic unwind)")
	fmt.Println("level1: calling level2")
	level2()
	fmt.Println("level1: never reached")
}

// Runtime panics: index out of bounds, nil dereference, divide by zero.
func demoRuntimePanics() {
	safeRun("index out of bounds", func() {
		s := []int{1, 2, 3}
		_ = s[10]
	})

	safeRun("nil pointer dereference", func() {
		var p *int
		_ = *p
	})

	safeRun("integer divide by zero", func() {
		a, b := 10, 0
		_ = a / b
	})

	safeRun("type assertion failure", func() {
		var i interface{} = "hello"
		_ = i.(int)
	})
}

func safeRun(label string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  [%s] caught: %v\n", label, r)
		}
	}()
	fn()
}

func main() {
	fmt.Println("=== Panic basics ===")

	fmt.Println("\n-- Panic propagation (defers fire in reverse during unwind) --")
	safeRun("propagation demo", func() {
		level1()
	})

	fmt.Println("\n-- Runtime panics (all caught by recover) --")
	demoRuntimePanics()

	fmt.Println("\n-- Panic with different value types --")
	safeRun("panic(string)", func() { panic("a string") })
	safeRun("panic(int)", func() { panic(42) })
	safeRun("panic(error)", func() { panic(fmt.Errorf("an error")) })
	safeRun("panic(struct)", func() {
		type MyErr struct{ Code int }
		panic(MyErr{404})
	})
}
