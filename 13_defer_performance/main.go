// Defer has a small performance cost. Understanding when it matters.
package main

import (
	"fmt"
	"sync"
	"time"
)

const iterations = 1_000_000

// Version with defer — convenient but slightly slower.
func withDefer(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
}

// Version without defer — faster but requires manual unlock on every path.
func withoutDefer(mu *sync.Mutex) {
	mu.Lock()
	mu.Unlock()
}

func benchmark(name string, fn func(), n int) time.Duration {
	start := time.Now()
	for i := 0; i < n; i++ {
		fn()
	}
	d := time.Since(start)
	fmt.Printf("  %-20s %d iter: %v (%.0f ns/op)\n",
		name, n, d, float64(d.Nanoseconds())/float64(n))
	return d
}

func main() {
	fmt.Println("=== Defer performance ===")
	fmt.Println("Defer has overhead but the compiler optimizes many cases.")
	fmt.Println()

	var mu sync.Mutex

	d1 := benchmark("with defer", func() { withDefer(&mu) }, iterations)
	d2 := benchmark("without defer", func() { withoutDefer(&mu) }, iterations)

	ratio := float64(d1) / float64(d2)
	fmt.Printf("\n  defer is ~%.1fx slower in this micro-benchmark\n", ratio)
	fmt.Println()
	fmt.Println("  Practical guidance:")
	fmt.Println("  - For most code: use defer (safety > micro-optimization)")
	fmt.Println("  - For hot inner loops: consider manual cleanup if profiling shows it matters")
	fmt.Println("  - Go 1.14+ made defer nearly zero-cost in many cases ('open-coded defer')")
	fmt.Println("  - Always profile before optimizing")
}
