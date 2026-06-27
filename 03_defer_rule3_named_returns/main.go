// Rule 3: Deferred functions may read and assign to the returning
// function's named return values.
package main

import "fmt"

// The blog post example: returns 2, not 1.
// defer increments i after return 1 sets i=1.
func blogExample() (i int) {
	defer func() { i++ }()
	return 1 // sets i=1, then defer runs i++ -> i=2
}

// Useful pattern: add error context in deferred cleanup.
func doWork(fail bool) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("doWork: %w", err)
		}
	}()
	if fail {
		err = fmt.Errorf("something went wrong")
		return
	}
	return nil
}

// Measure elapsed time and annotate the name.
func compute(name string) (result int, err error) {
	defer func() {
		fmt.Printf("[%s] result=%d err=%v\n", name, result, err)
	}()
	result = 42
	return
}

// Without named returns: defer CANNOT modify the return value.
func withoutNamed() int {
	x := 1
	defer func() { x++ }() // modifies x, NOT the return value
	return x                // return value is a copy of x at this point
}

// Demonstrate the difference clearly.
func namedVsAnonymous() {
	fmt.Println("named return:    ", blogExample())  // 2
	fmt.Println("anonymous return:", withoutNamed()) // 1
}

func main() {
	fmt.Println("=== Rule 3: Deferred functions can modify named return values ===")

	fmt.Println("\n-- Blog post example (returns 2) --")
	fmt.Println("blogExample() =", blogExample())

	fmt.Println("\n-- Error wrapping via named return --")
	err := doWork(true)
	fmt.Println("wrapped error:", err)
	err2 := doWork(false)
	fmt.Println("no error:", err2)

	fmt.Println("\n-- Logging result via named return --")
	compute("multiply")

	fmt.Println("\n-- Named vs anonymous return comparison --")
	namedVsAnonymous()
}
