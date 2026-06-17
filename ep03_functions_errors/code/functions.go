package main

import (
	"errors"
	"fmt"
	"os"
)

// divide returns the result and an error if b is zero.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// sum accepts any number of ints.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// makeCounter returns a closure that increments and returns a counter.
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// countLines counts lines in a file using defer to close it.
func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("countLines: %w", err)
	}
	defer f.Close()

	lines := 0
	buf := make([]byte, 4096)
	for {
		n, err := f.Read(buf)
		for _, b := range buf[:n] {
			if b == '\n' {
				lines++
			}
		}
		if err != nil {
			break
		}
	}
	return lines, nil
}

func main() {
	// Multiple returns and error handling
	result, err := divide(10, 3)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("10 / 3 = %.4f\n", result)

	_, err = divide(5, 0)
	if err != nil {
		fmt.Println("Got expected error:", err)
	}

	// Variadic function
	fmt.Println("sum(1,2,3):", sum(1, 2, 3))
	nums := []int{4, 5, 6}
	fmt.Println("sum(nums...):", sum(nums...))

	// Closures
	counter := makeCounter()
	fmt.Println(counter(), counter(), counter()) // 1 2 3

	// countLines demo (will error because file doesn't exist — shows error wrapping)
	_, err = countLines("nonexistent.txt")
	if err != nil {
		fmt.Println("Wrapped error:", err)
		fmt.Println("Is os.ErrNotExist:", errors.Is(err, os.ErrNotExist))
	}
}
