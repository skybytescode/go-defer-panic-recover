// Rule 2: Deferred function calls execute in LIFO (Last In, First Out) order.
// Think of it as a stack: last pushed is first executed.
package main

import "fmt"

func lifoBasic() {
	defer fmt.Println("first deferred  (runs last)")
	defer fmt.Println("second deferred (runs middle)")
	defer fmt.Println("third deferred  (runs first)")
	fmt.Println("function body")
}

func lifoLoop() {
	fmt.Print("lifoLoop output: ")
	for i := 0; i < 4; i++ {
		defer fmt.Print(i, " ")
	}
	// Defers: [0, 1, 2, 3] -> executes 3, 2, 1, 0
}

func lifoCleanup() {
	fmt.Println("open connection A")
	defer fmt.Println("close connection A") // runs last (after B and C)

	fmt.Println("open connection B")
	defer fmt.Println("close connection B")

	fmt.Println("open connection C")
	defer fmt.Println("close connection C") // runs first
}

func lifoWithError() {
	fmt.Println("step 1: allocate resource")
	defer fmt.Println("cleanup step 1")

	fmt.Println("step 2: open file")
	defer fmt.Println("cleanup step 2")

	fmt.Println("step 3: begin transaction")
	defer fmt.Println("cleanup step 3") // unwinds in reverse order

	fmt.Println("doing work...")
}

func main() {
	fmt.Println("=== Rule 2: Deferred calls execute in LIFO order ===")

	fmt.Println("\n-- lifoBasic --")
	lifoBasic()

	fmt.Println("\n-- lifoLoop (prints 3 2 1 0) --")
	lifoLoop()
	fmt.Println() // newline after lifoLoop's deferred prints

	fmt.Println("\n-- lifoCleanup (resources closed in reverse open order) --")
	lifoCleanup()

	fmt.Println("\n-- lifoWithError --")
	lifoWithError()
}
