// Function entry/exit tracing using defer.
// A classic Go idiom: defer trace(name)() — note the double call.
package main

import (
	"fmt"
	"strings"
	"time"
)

var depth int

func trace(name string) func() {
	depth++
	indent := strings.Repeat("  ", depth)
	fmt.Printf("%s→ ENTER %s\n", indent, name)
	start := time.Now()
	return func() {
		elapsed := time.Since(start)
		fmt.Printf("%s← EXIT  %s (%v)\n", indent, name, elapsed)
		depth--
	}
}

// defer trace("funcName")() — the () at the end calls the returned func at exit.
func a() {
	defer trace("a")()
	fmt.Println("   a: doing work")
	b()
	c()
}

func b() {
	defer trace("b")()
	fmt.Println("   b: doing work")
	d()
}

func c() {
	defer trace("c")()
	fmt.Println("   c: doing work")
}

func d() {
	defer trace("d")()
	fmt.Println("   d: doing work")
	time.Sleep(time.Millisecond)
}

// Practical: time a database query simulation.
func timeIt(label string) func() {
	start := time.Now()
	return func() {
		fmt.Printf("  [TIMING] %s: %v\n", label, time.Since(start))
	}
}

func queryDB(query string) []string {
	defer timeIt("queryDB: " + query)()
	time.Sleep(2 * time.Millisecond)
	return []string{"row1", "row2", "row3"}
}

func main() {
	fmt.Println("=== Function tracing with defer ===")
	fmt.Println("\nCall tree: a -> b -> d, a -> c")
	a()

	fmt.Println("\n=== Timing with defer ===")
	rows := queryDB("SELECT * FROM users")
	fmt.Println("  rows:", rows)
}
