// Panic in a goroutine CANNOT be recovered from another goroutine.
// Each goroutine must recover its own panics.
package main

import (
	"fmt"
	"sync"
	"time"
)

// Safe goroutine wrapper — recovers its own panics.
func safeGo(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("  [safeGo] recovered: %v\n", r)
			}
		}()
		fn()
	}()
}

// Worker that may panic.
func riskyWorker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  worker %d: recovered from panic: %v\n", id, r)
		}
	}()
	if id%2 == 0 {
		panic(fmt.Sprintf("worker %d panicked", id))
	}
	fmt.Printf("  worker %d: completed normally\n", id)
}

// Server handler that must not crash even if handler panics.
type Handler func(req string) string

func safeServe(h Handler, req string) (result string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panic: %v", r)
		}
	}()
	result = h(req)
	return
}

func main() {
	fmt.Println("=== Panic and goroutines ===")

	fmt.Println("\n-- safeGo: each goroutine recovers its own panic --")
	var wg sync.WaitGroup
	for i := 1; i <= 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			safeRun := func() {
				defer func() {
					if r := recover(); r != nil {
						fmt.Printf("  goroutine %d recovered: %v\n", id, r)
					}
				}()
				if id == 2 {
					panic("goroutine 2 panics!")
				}
				fmt.Printf("  goroutine %d: ok\n", id)
			}
			safeRun()
		}(i)
	}
	wg.Wait()

	fmt.Println("\n-- Worker pool with per-worker panic recovery --")
	var wg2 sync.WaitGroup
	for i := 1; i <= 6; i++ {
		wg2.Add(1)
		go riskyWorker(i, &wg2)
	}
	wg2.Wait()

	fmt.Println("\n-- HTTP-style handler with panic recovery --")
	handlers := []struct {
		name    string
		handler Handler
	}{
		{"good", func(req string) string { return "OK: " + req }},
		{"panicky", func(req string) string { panic("handler exploded") }},
		{"nil-map", func(req string) string {
			var m map[string]string
			return m["key"] // panics: assignment to nil map... actually just returns ""
		}},
	}
	for _, h := range handlers {
		result, err := safeServe(h.handler, "test-request")
		fmt.Printf("  %-10s result=%q err=%v\n", h.name, result, err)
	}

	time.Sleep(time.Millisecond) // let goroutines settle
}

func safeRun(fn func()) {
	defer func() { recover() }()
	fn()
}
