// Recovery middleware pattern: a function wrapper that catches panics
// and converts them to errors. Useful for HTTP handlers, RPC handlers, etc.
package main

import (
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
)

// PanicError wraps the panic value and stack trace.
type PanicError struct {
	Value      interface{}
	StackTrace string
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("panic: %v", e.Value)
}

// RecoverMiddleware wraps a function and converts panics to *PanicError.
func RecoverMiddleware(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			stack := string(debug.Stack())
			// Truncate stack for readability
			lines := strings.Split(stack, "\n")
			if len(lines) > 8 {
				lines = lines[:8]
			}
			err = &PanicError{
				Value:      r,
				StackTrace: strings.Join(lines, "\n"),
			}
		}
	}()
	return fn()
}

// Simulate HTTP-style handler dispatch.
type Request struct{ Path, Method string }
type Response struct {
	Status int
	Body   string
}

type HandlerFunc func(Request) Response

func safeDispatch(h HandlerFunc, req Request) (resp Response, err error) {
	defer func() {
		if r := recover(); r != nil {
			resp = Response{Status: 500, Body: "Internal Server Error"}
			err = fmt.Errorf("handler panic: %v", r)
		}
	}()
	resp = h(req)
	return
}

func main() {
	fmt.Println("=== Recovery middleware ===")

	fmt.Println("\n-- RecoverMiddleware: panic -> *PanicError --")
	tasks := []struct {
		name string
		fn   func() error
	}{
		{"success", func() error { return nil }},
		{"error return", func() error { return errors.New("normal error") }},
		{"string panic", func() error { panic("something broke") }},
		{"nil deref", func() error {
			var p *int
			_ = *p
			return nil
		}},
	}

	for _, t := range tasks {
		err := RecoverMiddleware(t.fn)
		var pe *PanicError
		switch {
		case err == nil:
			fmt.Printf("  %-15s -> OK\n", t.name)
		case errors.As(err, &pe):
			fmt.Printf("  %-15s -> PANIC: %v\n", t.name, pe.Value)
		default:
			fmt.Printf("  %-15s -> ERROR: %v\n", t.name, err)
		}
	}

	fmt.Println("\n-- HTTP handler dispatch with panic recovery --")
	handlers := map[string]HandlerFunc{
		"/":      func(r Request) Response { return Response{200, "Hello!"} },
		"/panic": func(r Request) Response { panic("handler exploded") },
		"/ok":    func(r Request) Response { return Response{200, "OK"} },
	}

	requests := []Request{
		{"/", "GET"},
		{"/panic", "GET"},
		{"/ok", "GET"},
		{"/unknown", "GET"},
	}

	for _, req := range requests {
		h, ok := handlers[req.Path]
		if !ok {
			fmt.Printf("  %-12s -> 404 Not Found\n", req.Path)
			continue
		}
		resp, err := safeDispatch(h, req)
		if err != nil {
			fmt.Printf("  %-12s -> %d PANIC: %v\n", req.Path, resp.Status, err)
		} else {
			fmt.Printf("  %-12s -> %d %s\n", req.Path, resp.Status, resp.Body)
		}
	}
}
