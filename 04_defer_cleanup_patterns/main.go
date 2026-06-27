// Common cleanup patterns using defer: files, mutexes, WaitGroups, tickers.
package main

import (
	"fmt"
	"os"
	"sync"
)

// File cleanup — the canonical defer use case.
func withTempFile(fn func(*os.File) error) error {
	f, err := os.CreateTemp("", "defer-demo-*.txt")
	if err != nil {
		return err
	}
	defer func() {
		f.Close()
		os.Remove(f.Name())
		fmt.Println("  temp file cleaned up:", f.Name())
	}()
	return fn(f)
}

// Mutex — defer ensures Unlock even on panic.
type SafeMap struct {
	mu   sync.Mutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{data: make(map[string]int)}
}

func (m *SafeMap) Set(k string, v int) {
	m.mu.Lock()
	defer m.mu.Unlock() // always unlocks, even if panic
	m.data[k] = v
}

func (m *SafeMap) Get(k string) (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.data[k]
	return v, ok
}

// WaitGroup — defer Done ensures goroutine always signals completion.
func fanOut(tasks []string) {
	var wg sync.WaitGroup
	results := make(chan string, len(tasks))

	for _, task := range tasks {
		wg.Add(1)
		go func(t string) {
			defer wg.Done() // guaranteed even if task panics
			results <- fmt.Sprintf("done: %s", t)
		}(task)
	}

	wg.Wait()
	close(results)
	for r := range results {
		fmt.Println(" ", r)
	}
}

// Tracing — enter/exit logging with defer.
func trace(name string) func() {
	fmt.Printf("  ENTER %s\n", name)
	return func() {
		fmt.Printf("  EXIT  %s\n", name)
	}
}

func processOrder(id int) {
	defer trace(fmt.Sprintf("processOrder(%d)", id))()
	fmt.Printf("  working on order %d\n", id)
}

func main() {
	fmt.Println("=== Common defer cleanup patterns ===")

	fmt.Println("\n-- File cleanup --")
	err := withTempFile(func(f *os.File) error {
		f.WriteString("hello defer")
		fmt.Println("  wrote to:", f.Name())
		return nil
	})
	fmt.Println("  err:", err)

	fmt.Println("\n-- Mutex-protected map --")
	m := NewSafeMap()
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			m.Set(fmt.Sprintf("k%d", n), n*n)
		}(i)
	}
	wg.Wait()
	v, _ := m.Get("k5")
	fmt.Println("  k5 =", v)

	fmt.Println("\n-- WaitGroup fan-out --")
	fanOut([]string{"A", "B", "C", "D"})

	fmt.Println("\n-- Function tracing --")
	processOrder(42)
	processOrder(99)
}
