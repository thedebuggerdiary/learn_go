---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Structs, Methods & Interfaces
### Episode 4 — Go from Scratch
**The Debugger Diary**

---

# Go Has No Classes

Go replaces classes with three independent concepts:

| Python / Java | Go |
|---|---|
| `class` with data | `struct` — data only |
| Methods on a class | Methods on any type |
| Abstract class / interface | `interface` — implicit |
| Inheritance | Embedding |

Each piece does one job. You compose them instead of inheriting.

---

# Structs — Grouping Data

```go
type Person struct {
    Name string
    Age  int
    Email string
}

// Create a struct value
alice := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}

// Access fields
fmt.Println(alice.Name)  // Alice
fmt.Println(alice.Age)   // 30

// Update a field
alice.Age = 31
```

Fields starting with a capital letter are **exported** (public). Lowercase fields are **unexported** (package-private).

---

# Struct Literals and new()

```go
// Named fields — preferred
p := Person{Name: "Bob", Age: 25}

// Positional — avoid: fragile, breaks when you add fields
p := Person{"Bob", 25, "bob@example.com"}

// Pointer to struct
pp := &Person{Name: "Carol", Age: 28}
pp.Name = "Caroline"  // Go auto-dereferences: pp.Name, not (*pp).Name

// new() — allocates zero-value struct, returns pointer
pp2 := new(Person)
pp2.Name = "Dave"
```

---

# Methods

A method is a function with a **receiver** — the type it belongs to.

```go
type Rectangle struct {
    Width, Height float64
}

// Value receiver — receives a copy
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Value receiver
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

rect := Rectangle{Width: 5, Height: 3}
fmt.Println(rect.Area())      // 15
fmt.Println(rect.Perimeter()) // 16
```

---

# Value vs Pointer Receivers

```go
type Counter struct{ count int }

// Value receiver — copy; original NOT modified
func (c Counter) ValueIncrement() {
    c.count++  // modifies the copy, not the original
}

// Pointer receiver — original IS modified
func (c *Counter) Increment() {
    c.count++
}

func (c *Counter) Value() int {
    return c.count
}

c := Counter{}
c.ValueIncrement()
fmt.Println(c.Value()) // 0 — unchanged!
c.Increment()
fmt.Println(c.Value()) // 1
```

Use pointer receivers when the method modifies the struct, or the struct is large.

---

# Interfaces — Implicit Satisfaction

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

Any type that has `Area() float64` and `Perimeter() float64` methods **automatically** satisfies `Shape`. No `implements` keyword needed.

```go
type Circle struct{ Radius float64 }

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// Rectangle from before already satisfies Shape!

func printShapeInfo(s Shape) {
    fmt.Printf("Area: %.2f  Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

printShapeInfo(Rectangle{5, 3})     // Area: 15.00  Perimeter: 16.00
printShapeInfo(Circle{Radius: 4})   // Area: 50.27  Perimeter: 25.13
```

---

# The Stringer Interface

```go
type Stringer interface {
    String() string
}
```

Implement `String() string` on any type and `fmt.Println` uses it automatically:

```go
func (p Person) String() string {
    return fmt.Sprintf("%s (age %d)", p.Name, p.Age)
}

alice := Person{Name: "Alice", Age: 30}
fmt.Println(alice)  // Alice (age 30)
```

This is Go's equivalent of Python's `__str__`.

---

# Embedding — Composing Types

Go has no inheritance. Instead, you embed one struct inside another:

```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " makes a sound"
}

type Dog struct {
    Animal        // embed — Dog "inherits" Animal's fields and methods
    Breed string
}

d := Dog{Animal: Animal{Name: "Rex"}, Breed: "Labrador"}
fmt.Println(d.Name)    // Rex   — promoted field
fmt.Println(d.Speak()) // Rex makes a sound — promoted method
```

---

# Type Assertions and Type Switches

```go
var s Shape = Circle{Radius: 3}

// Type assertion — extract the concrete type
c, ok := s.(Circle)
if ok {
    fmt.Println("Radius:", c.Radius)
}

// Type switch — handle multiple types
func describe(s Shape) {
    switch v := s.(type) {
    case Circle:
        fmt.Printf("Circle with radius %.2f\n", v.Radius)
    case Rectangle:
        fmt.Printf("Rectangle %gx%g\n", v.Width, v.Height)
    default:
        fmt.Printf("Unknown shape: %T\n", v)
    }
}
```

---

# Key Takeaways

- `struct` holds data; methods are defined separately with a receiver
- Value receiver `(r Rectangle)` — copy; pointer receiver `(r *Rectangle)` — modifies original
- Interfaces are **implicit** — implement the methods, you satisfy the interface
- Small interfaces are idiomatic: `io.Reader`, `io.Writer`, `fmt.Stringer` each have one method
- Embedding composes types; promoted fields and methods appear directly on the outer type
- Type assertion `s.(T)` — extract concrete type; type switch for multiple cases

---

# What's Next — Episode 5

**Slices, Maps & Range**

- Arrays vs slices — why you almost always use slices
- `make`, `append`, `len`, `cap` — working with slices
- Maps — `make`, `delete`, the comma-ok idiom
- `range` — iterate over slices, maps, strings, and channels

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
