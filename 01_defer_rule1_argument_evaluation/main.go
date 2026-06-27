// Rule 1: A deferred function's arguments are evaluated when the defer
// statement is evaluated — NOT when the deferred call executes.
package main

import "fmt"

func rule1Basic() {
	i := 0
	defer fmt.Println("defer sees i =", i) // i captured as 0 here
	i++
	fmt.Println("at return, i =", i)
}

func rule1WithClosure() {
	i := 0
	// Closure captures i by reference — sees updated value
	defer func() { fmt.Println("closure sees i =", i) }()
	i++
	fmt.Println("at return, i =", i)
}

func rule1Multiple() {
	x, y := 10, 20
	defer fmt.Printf("x=%d y=%d (captured at defer time)\n", x, y)
	x = 100
	y = 200
	fmt.Printf("x=%d y=%d (at return)\n", x, y)
}

func main() {
	fmt.Println("=== Rule 1: Arguments evaluated at defer time ===")
	fmt.Println("\n-- rule1Basic --")
	rule1Basic()

	fmt.Println("\n-- rule1WithClosure (closure captures by reference) --")
	rule1WithClosure()

	fmt.Println("\n-- rule1Multiple --")
	rule1Multiple()

	fmt.Println("\nKey takeaway:")
	fmt.Println("  defer fmt.Println(expr)  -> expr evaluated NOW")
	fmt.Println("  defer func() { use(x) }  -> x evaluated LATER (closure)")
}
