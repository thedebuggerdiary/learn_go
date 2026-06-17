# Episode 4 — Structs, Methods & Interfaces

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episode 3 — Functions, Multiple Returns & Errors

---

## Episode Overview

Go has no classes, no inheritance, and no `implements` keyword. Instead it gives you three composable tools: `struct` for grouping data, methods for attaching behavior to types, and interfaces for expressing what a type can do. In this episode we cover all three and see how they compose to build clean, extensible designs.

---

## Section 1: Structs

A struct is a composite type that groups related fields together. It is Go's primary way to model data.

```go
type Person struct {
    Name  string
    Age   int
    Email string
}
```

### Creating struct values

```go
// Named field initialization — preferred
alice := Person{
    Name:  "Alice",
    Age:   30,
    Email: "alice@example.com",
}

// Positional — avoid; breaks when you add or reorder fields
p := Person{"Bob", 25, "bob@example.com"}
```

### Accessing and modifying fields

```go
fmt.Println(alice.Name)  // Alice
alice.Age = 31
fmt.Println(alice.Age)   // 31
```

### Exported vs unexported fields

Fields starting with a **capital letter** are exported — visible to code outside the package. Lowercase fields are unexported — package-private.

```go
type Config struct {
    Host     string  // exported — other packages can read/write
    Port     int     // exported
    password string  // unexported — only this package can access it
}
```

### Struct zero value

Every struct field is initialized to its zero value if not specified:

```go
var p Person
fmt.Println(p.Name)  // ""
fmt.Println(p.Age)   // 0
```

### Pointers to structs

```go
pp := &Person{Name: "Carol", Age: 28}
pp.Age = 29           // Go auto-dereferences — no need for (*pp).Age
fmt.Println(pp.Age)   // 29
```

`new(T)` allocates a zero-value `T` and returns a `*T`:

```go
pp2 := new(Person)
pp2.Name = "Dave"
```

---

## Section 2: Methods

A method is a function with a receiver. The receiver appears between the `func` keyword and the method name:

```go
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

rect := Rectangle{Width: 5, Height: 3}
fmt.Println(rect.Area())       // 15
fmt.Println(rect.Perimeter())  // 16
```

### Methods on non-struct types

You can define methods on any named type in the same package — not just structs:

```go
type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
    return Fahrenheit(c*9/5 + 32)
}

boiling := Celsius(100)
fmt.Println(boiling.ToFahrenheit())  // 212
```

---

## Section 3: Value Receivers vs Pointer Receivers

The receiver type determines whether the method receives a copy of the value or a pointer to it.

### Value receiver — works on a copy

```go
func (r Rectangle) Scale(factor float64) Rectangle {
    return Rectangle{Width: r.Width * factor, Height: r.Height * factor}
}
```

The original `r` is unchanged. Value receivers are used when:
- The method does not need to modify the receiver
- The receiver is a small struct (cheap to copy)
- The method returns a new value

### Pointer receiver — works on the original

```go
type Counter struct {
    count int
}

func (c *Counter) Increment() {
    c.count++
}

func (c *Counter) Reset() {
    c.count = 0
}

func (c Counter) Value() int {
    return c.count
}
```

```go
c := Counter{}
c.Increment()
c.Increment()
fmt.Println(c.Value())  // 2
c.Reset()
fmt.Println(c.Value())  // 0
```

Pointer receivers are used when:
- The method needs to modify the receiver
- The receiver is a large struct (avoid copying)
- Consistency: if any method on the type uses a pointer receiver, all methods should

**Go auto-takes the address:** If you have `c Counter` (not a pointer) and call `c.Increment()`, Go automatically passes `&c` because the method has a pointer receiver. This only works on addressable values (variables, not literals).

---

## Section 4: Interfaces

An interface type specifies a set of methods. Any concrete type that implements all the methods of an interface **automatically** satisfies that interface — no explicit declaration is needed.

```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

`Rectangle` already has `Area()` and `Perimeter()` methods — it satisfies `Shape` without any extra code.

```go
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}
```

Now both `Rectangle` and `Circle` satisfy `Shape`:

```go
func totalArea(shapes []Shape) float64 {
    total := 0.0
    for _, s := range shapes {
        total += s.Area()
    }
    return total
}

shapes := []Shape{
    Rectangle{Width: 5, Height: 3},
    Circle{Radius: 4},
    Rectangle{Width: 2, Height: 2},
}
fmt.Printf("Total area: %.2f\n", totalArea(shapes))  // Total area: 72.27
```

### Small interfaces

Go's standard library uses very small interfaces. `io.Reader` has one method; `io.Writer` has one method. This makes it easy to satisfy interfaces and compose them:

```go
// io package (simplified)
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

type ReadWriter interface {
    Reader
    Writer
}
```

Interface embedding lets you compose interfaces from smaller ones.

### The empty interface: any

`interface{}` (or `any` in Go 1.18+) is satisfied by every type:

```go
func printAnything(v any) {
    fmt.Printf("%T: %v\n", v, v)
}

printAnything(42)           // int: 42
printAnything("hello")      // string: hello
printAnything([]int{1, 2})  // []int: [1 2]
```

Use `any` sparingly — it sacrifices type safety. Prefer a concrete type or a specific interface.

---

## Section 5: Standard Interfaces Worth Knowing

### fmt.Stringer

```go
type Stringer interface {
    String() string
}
```

Implement `String() string` and `fmt.Println` / `fmt.Printf %v` will use it:

```go
type Point struct{ X, Y float64 }

func (p Point) String() string {
    return fmt.Sprintf("(%.1f, %.1f)", p.X, p.Y)
}

pt := Point{3, 4}
fmt.Println(pt)           // (3.0, 4.0)
fmt.Printf("Point: %v\n", pt)  // Point: (3.0, 4.0)
```

### error

Already covered in Episode 3, but worth noting: `error` is just an interface with `Error() string`. Any type can be an error.

### io.Reader and io.Writer

These are the backbone of Go's I/O system. `os.File`, `bytes.Buffer`, `strings.Reader`, `http.Response.Body` all implement them.

---

## Section 6: Embedding

Embedding is Go's alternative to inheritance. You embed one type inside another to promote its fields and methods:

```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " says hello"
}

type Dog struct {
    Animal        // embedded — no field name
    Breed string
}

d := Dog{
    Animal: Animal{Name: "Rex"},
    Breed:  "Labrador",
}

fmt.Println(d.Name)    // Rex — promoted from Animal
fmt.Println(d.Speak()) // Rex says hello — promoted from Animal
fmt.Println(d.Breed)   // Labrador
```

The embedded type's fields and methods are promoted to the outer type. If `Dog` defines its own `Speak()` method, it shadows the embedded one:

```go
func (d Dog) Speak() string {
    return d.Name + " barks"
}

fmt.Println(d.Speak())        // Rex barks — Dog's method
fmt.Println(d.Animal.Speak()) // Rex says hello — explicit access to embedded method
```

### Embedding interfaces in structs

A common pattern is embedding an interface inside a struct to provide a default implementation:

```go
type LoggingWriter struct {
    io.Writer          // embed the interface
    prefix string
}

func (lw LoggingWriter) Write(p []byte) (n int, err error) {
    fmt.Printf("[%s] %s", lw.prefix, p)
    return lw.Writer.Write(p)  // delegate to the embedded writer
}
```

---

## Section 7: Type Assertions and Type Switches

### Type assertion

A type assertion extracts the concrete value from an interface:

```go
var s Shape = Circle{Radius: 3}

// Single-value form — panics if wrong type
c := s.(Circle)
fmt.Println(c.Radius)  // 3

// Two-value form — safe; ok is false if wrong type
c, ok := s.(Circle)
if ok {
    fmt.Println("It's a circle with radius", c.Radius)
}
r, ok := s.(Rectangle)
fmt.Println(ok)  // false
```

### Type switch

```go
func describe(s Shape) string {
    switch v := s.(type) {
    case Circle:
        return fmt.Sprintf("circle r=%.2f area=%.2f", v.Radius, v.Area())
    case Rectangle:
        return fmt.Sprintf("rect %gx%g area=%.2f", v.Width, v.Height, v.Area())
    default:
        return fmt.Sprintf("unknown shape: %T", v)
    }
}
```

---

## Key Takeaways

- `struct` groups data; fields are exported (capital) or unexported (lowercase)
- Methods are defined on a type with `func (r ReceiverType) MethodName() ReturnType`
- Value receiver — copy, no modification; pointer receiver — modifies the original
- Interfaces are satisfied implicitly — implement the methods, you satisfy the interface
- Keep interfaces small: `Stringer`, `Reader`, `Writer` each have one method
- Embedding promotes fields and methods — composition over inheritance
- `s.(T)` — type assertion; `switch v := s.(type)` — type switch for multiple types

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `cannot call pointer method on T` | Method has pointer receiver; value is not addressable | Assign to variable first: `t := T{}; t.Method()` |
| `T does not implement Shape (missing Area method)` | Type doesn't implement all interface methods | Add the missing method to the type |
| `interface conversion: interface is X, not Y` | Type assertion failed | Use the two-value form: `v, ok := s.(T)` |

---

## Further Reading

- go.dev/tour/methods — Go tour: methods and interfaces
- go.dev/doc/effective_go#interfaces — Effective Go: interfaces
- pkg.go.dev/io — io package: Reader, Writer, and friends
- Episode 5: Slices, Maps & Range
