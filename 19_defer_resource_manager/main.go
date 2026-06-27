// Resource manager pattern: collect multiple closers, release all on exit.
// Useful when acquiring several resources that may partially fail.
package main

import (
	"fmt"
	"io"
)

// Closer is a convenience type that collects io.Closers and closes all.
type MultiCloser struct {
	closers []io.Closer
	errors  []error
}

func (mc *MultiCloser) Add(c io.Closer) {
	mc.closers = append(mc.closers, c)
}

// CloseAll closes in LIFO order, collecting all errors.
func (mc *MultiCloser) CloseAll() error {
	for i := len(mc.closers) - 1; i >= 0; i-- {
		if err := mc.closers[i].Close(); err != nil {
			mc.errors = append(mc.errors, err)
		}
	}
	if len(mc.errors) > 0 {
		return fmt.Errorf("%d close error(s): %v", len(mc.errors), mc.errors[0])
	}
	return nil
}

// FakeDB simulates a database connection.
type FakeDB struct {
	name   string
	closed bool
}

func OpenDB(name string) (*FakeDB, error) {
	fmt.Printf("  opened db: %s\n", name)
	return &FakeDB{name: name}, nil
}

func (db *FakeDB) Close() error {
	if db.closed {
		return fmt.Errorf("db %s: already closed", db.name)
	}
	db.closed = true
	fmt.Printf("  closed db: %s\n", db.name)
	return nil
}

func (db *FakeDB) Query(q string) string {
	if db.closed {
		panic("query on closed DB: " + db.name)
	}
	return fmt.Sprintf("result of %q from %s", q, db.name)
}

// FakeFile simulates a file handle.
type FakeFile struct {
	name   string
	closed bool
}

func OpenFile(name string) (*FakeFile, error) {
	fmt.Printf("  opened file: %s\n", name)
	return &FakeFile{name: name}, nil
}

func (f *FakeFile) Close() error {
	if f.closed {
		return fmt.Errorf("file %s: already closed", f.name)
	}
	f.closed = true
	fmt.Printf("  closed file: %s\n", f.name)
	return nil
}

func processWithResources() (err error) {
	var mc MultiCloser
	defer func() {
		if cerr := mc.CloseAll(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	db1, err := OpenDB("primary")
	if err != nil {
		return
	}
	mc.Add(db1)

	db2, err := OpenDB("replica")
	if err != nil {
		return // db1 will still be closed via MultiCloser
	}
	mc.Add(db2)

	file, err := OpenFile("output.csv")
	if err != nil {
		return
	}
	mc.Add(file)

	// Do work
	fmt.Println("  ", db1.Query("SELECT * FROM users LIMIT 5"))
	fmt.Println("  ", db2.Query("SELECT count(*) FROM orders"))

	return nil
}

func main() {
	fmt.Println("=== Resource manager: MultiCloser with defer ===")

	fmt.Println("\n-- processWithResources (opens 3 resources, closes all via defer) --")
	err := processWithResources()
	fmt.Println("  result:", err)
}
