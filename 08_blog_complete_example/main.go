// The complete f/g example from the Go blog post.
// Demonstrates panic propagation through the call stack,
// deferred functions firing during unwind, and recover.
package main

import "fmt"

func main() {
	fmt.Println("=== Blog post: complete panic/recover example ===\n")

	fmt.Println("--- With recover ---")
	f()
	fmt.Println("Returned normally from f.")

	fmt.Println("\n--- Annotated output explanation ---")
	fmt.Println("g(0): prints, defers, calls g(1)")
	fmt.Println("g(1): prints, defers, calls g(2)")
	fmt.Println("g(2): prints, defers, calls g(3)")
	fmt.Println("g(3): prints, defers, calls g(4)")
	fmt.Println("g(4): i>3, PANICS with value 4")
	fmt.Println("Unwind: defer g(3), defer g(2), defer g(1), defer g(0)")
	fmt.Println("recover() in f() catches the panic value 4")
	fmt.Println("f() returns normally -> main continues")
}

func f() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered in f", r)
		}
	}()
	fmt.Println("Calling g.")
	g(0)
	fmt.Println("Returned normally from g.")
}

func g(i int) {
	if i > 3 {
		fmt.Println("Panicking!")
		panic(fmt.Sprintf("%v", i))
	}
	defer fmt.Println("Defer in g", i)
	fmt.Println("Printing in g", i)
	g(i + 1)
}
