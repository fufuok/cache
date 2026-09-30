package main

import (
	"fmt"

	"github.com/fufuok/cache/xsync"
)

func main() {
	m := xsync.NewMap[string, int]()

	m.Store("A", 1)

	val, ok := m.Load("A")
	// A 1 true
	fmt.Println("A", val, ok)

	val, ok = m.LoadOrStore("B", 2)
	// B 2 false
	fmt.Println("B", val, ok)

	val, ok = m.LoadAndStore("B", 3)
	// B 2 true
	fmt.Println("B", val, ok)

	val, ok = m.LoadAndDelete("B")
	// B 3 true
	fmt.Println("B", val, ok)

	m.Store("C", 4)
	m.Store("C", 5)
	m.LoadOrStore("D", 6)

	// Range order is not stable.
	m.Range(func(key string, value int) bool {
		fmt.Printf("Key -> %s | Value -> %d\n", key, value)
		return true
	})

	m.Delete("A")
	m.Delete("C")
	m.Delete("D")
	// delete is safe even if a key doesn't exist
	m.Delete("B")
	m.Delete("E")

	if m.Size() == 0 {
		fmt.Println("map size is 0")
	}
}

// Output:
// A 1 true
// B 2 false
// B 2 true
// B 3 true
// Key -> ... | Value -> ...  (A, C, and D; order is not stable)
// map size is 0
