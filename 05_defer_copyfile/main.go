// The CopyFile example from the blog post.
// Demonstrates how defer simplifies cleanup with multiple return paths.
package main

import (
	"fmt"
	"io"
	"os"
)

// Without defer — manual cleanup on every return path (error-prone).
func copyFileManual(dstName, srcName string) (written int64, err error) {
	src, err := os.Open(srcName)
	if err != nil {
		return
	}
	dst, err := os.Create(dstName)
	if err != nil {
		src.Close() // must remember to close src here
		return
	}
	written, err = io.Copy(dst, src)
	dst.Close() // and close both here
	src.Close()
	return
}

// With defer — the blog post version. Clean and safe.
func copyFileDefer(dstName, srcName string) (written int64, err error) {
	src, err := os.Open(srcName)
	if err != nil {
		return
	}
	defer src.Close() // guaranteed regardless of what happens below

	dst, err := os.Create(dstName)
	if err != nil {
		return
	}
	defer dst.Close() // guaranteed

	return io.Copy(dst, src)
}

func main() {
	fmt.Println("=== CopyFile: defer eliminates manual cleanup on every path ===")

	// Create source file
	src, _ := os.CreateTemp("", "src-*.txt")
	src.WriteString("Hello from the source file!\nDefer makes cleanup easy.")
	src.Close()
	defer os.Remove(src.Name())

	// Copy with defer version
	dst, _ := os.CreateTemp("", "dst-*.txt")
	dstName := dst.Name()
	dst.Close()
	defer os.Remove(dstName)

	n, err := copyFileDefer(dstName, src.Name())
	fmt.Printf("copied %d bytes, err=%v\n", n, err)

	data, _ := os.ReadFile(dstName)
	fmt.Printf("contents:\n%s\n", data)

	// Demonstrate error path — defer still cleans up
	_, err2 := copyFileDefer("/tmp/dst.txt", "/nonexistent/file.txt")
	fmt.Println("error path:", err2)
}
