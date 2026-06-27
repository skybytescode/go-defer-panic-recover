// Defer works naturally with interfaces: io.Closer, http.ResponseWriter, etc.
package main

import (
	"fmt"
	"io"
	"strings"
)

// Any type implementing io.Closer can be deferred with defer r.Close().
type Resource struct {
	name   string
	closed bool
}

func (r *Resource) Read(p []byte) (n int, err error) {
	if r.closed {
		return 0, io.ErrClosedPipe
	}
	data := []byte("data from " + r.name)
	n = copy(p, data)
	return n, io.EOF
}

func (r *Resource) Close() error {
	if r.closed {
		return fmt.Errorf("%s: already closed", r.name)
	}
	r.closed = true
	fmt.Printf("  closed: %s\n", r.name)
	return nil
}

func openResource(name string) (io.ReadCloser, error) {
	fmt.Printf("  opened: %s\n", name)
	return &Resource{name: name}, nil
}

func processResource(name string) error {
	r, err := openResource(name)
	if err != nil {
		return err
	}
	defer r.Close() // works via io.Closer interface

	buf := make([]byte, 64)
	n, _ := r.Read(buf)
	fmt.Printf("  read %d bytes: %s\n", n, buf[:n])
	return nil
}

// Stack of closers: close all in LIFO order.
type Closer struct {
	closers []io.Closer
}

func (c *Closer) Add(rc io.Closer) {
	c.closers = append(c.closers, rc)
}

func (c *Closer) CloseAll() {
	for i := len(c.closers) - 1; i >= 0; i-- {
		if err := c.closers[i].Close(); err != nil {
			fmt.Printf("  close error: %v\n", err)
		}
	}
}

func main() {
	fmt.Println("=== Defer with interfaces ===")

	fmt.Println("\n-- processResource (defer r.Close() via io.Closer) --")
	processResource("database-connection")
	processResource("file-handle")

	fmt.Println("\n-- Closer stack --")
	var stack Closer
	for _, name := range []string{"A", "B", "C"} {
		r, _ := openResource(name)
		stack.Add(r)
	}
	defer stack.CloseAll()

	fmt.Println("\n-- strings.Reader implements io.Reader (no Close needed) --")
	sr := strings.NewReader("Hello, defer!")
	buf := make([]byte, 32)
	n, _ := sr.Read(buf)
	fmt.Printf("  read: %q\n", buf[:n])
}
