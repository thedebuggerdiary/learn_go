package main

import "fmt"

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

func (d Direction) String() string {
	return [...]string{"North", "East", "South", "West"}[d]
}

func main() {
	// Zero values
	var i int
	var f float64
	var s string
	var b bool
	fmt.Printf("Zero values — int: %v, float64: %v, string: %q, bool: %v\n", i, f, s, b)

	// Type inference
	name := "Debugger Diary"
	episode := 2
	pi := 3.14159
	fmt.Printf("Types — %T: %v, %T: %v, %T: %.5f\n", name, name, episode, episode, pi, pi)

	// Constants and iota
	fmt.Println("Directions:", North, East, South, West)

	// Pointer demo
	x := 42
	p := &x
	fmt.Printf("x=%d, &x=%p, *p=%d\n", x, p, *p)
	*p = 100
	fmt.Printf("After *p=100 — x=%d\n", x)

	// Multiple assignment and swap
	a, c := 10, 20
	fmt.Printf("Before swap: a=%d c=%d\n", a, c)
	a, c = c, a
	fmt.Printf("After swap:  a=%d c=%d\n", a, c)
}
