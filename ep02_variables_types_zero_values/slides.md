---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Variables, Types & Zero Values
### Episode 2 — Go from Scratch
**The Debugger Diary**

---

# Static vs Dynamic Typing

```python
# Python — type decided at runtime
x = 42
x = "hello"  # totally valid
```

```go
// Go — type fixed at compile time
var x int = 42
// x = "hello"  // compile error: cannot use "hello" (type string) as type int
```

In Go, every variable has a fixed type. The compiler catches type mismatches before the program runs. This eliminates an entire class of runtime errors.

---

# Two Ways to Declare Variables

**`var` — explicit declaration**
```go
var name string = "Alice"
var age  int    = 30
var pi   float64 = 3.14
var ok   bool   = true
```

**`:=` — short variable declaration (infer the type)**
```go
name := "Alice"   // string
age  := 30        // int
pi   := 3.14      // float64
ok   := true      // bool
```

`:=` is the idiomatic choice inside functions. `var` is used at package level or when you want to declare without initializing.

---

# Zero Values

In Go, every variable has a **zero value** — the default when you declare without assigning:

```go
var i int     // 0
var f float64 // 0.0
var s string  // ""  (empty string)
var b bool    // false
var p *int    // nil
```

There are **no uninitialized variables** in Go. This eliminates a huge class of bugs.

```go
var count int
count++           // perfectly safe: count was 0, now 1
fmt.Println(count) // 1
```

---

# Primitive Types

```go
// Integer types
var i   int    = 42      // platform-sized (64-bit on 64-bit OS)
var i8  int8   = 127     // -128 to 127
var i32 int32  = 2147483647
var i64 int64  = 9223372036854775807
var u   uint   = 42      // unsigned
var b   byte   = 255     // alias for uint8

// Float types
var f32 float32 = 3.14
var f64 float64 = 3.141592653589793  // prefer float64

// String and bool
var s string = "hello"
var ok bool  = true
```

Use `int` unless you have a specific reason to use a sized type.

---

# Type Inference in Action

The compiler infers the type from the right-hand side:

```go
x := 42          // int
y := 3.14        // float64
z := "hello"     // string
w := true        // bool

// Check types at runtime with %T:
fmt.Printf("%T %T %T %T\n", x, y, z, w)
// int float64 string bool
```

Inference does not mean dynamic typing. The type is fixed at compile time — you just don't have to write it.

---

# Constants and iota

```go
const Pi = 3.14159
const MaxRetries = 3
const Greeting = "Hello"
```

Constants are evaluated at compile time. They cannot be reassigned.

**iota — auto-incrementing constant generator:**

```go
type Direction int

const (
    North Direction = iota // 0
    East                   // 1
    South                  // 2
    West                   // 3
)
```

`iota` starts at 0 and increments by 1 for each `const` in the block. This is Go's idiomatic way to define enums.

---

# Multiple Assignment

```go
// Declare multiple vars at once
var x, y int = 1, 2

// Short form
a, b := 10, 20

// Swap — no temp variable needed
a, b = b, a
fmt.Println(a, b) // 20 10

// Discard a value with blank identifier _
value, _ := someFunction()
```

The blank identifier `_` tells Go "I know this value exists but I don't need it." Using `_` suppresses the "declared and not used" compile error.

---

# Pointers

A pointer holds the **memory address** of a value, not the value itself.

```go
x := 42
p := &x       // p is *int — a pointer to x

fmt.Println(x)  // 42
fmt.Println(p)  // 0xc0000b4008 (some address)
fmt.Println(*p) // 42 — dereference: read the value at the address

*p = 100      // write through the pointer
fmt.Println(x) // 100
```

Go has no pointer arithmetic. Pointers are mainly used to:
- Pass a value to a function so the function can modify it
- Avoid copying large structs (covered in Episode 4)

---

# Type Conversion

Go does **not** implicitly convert between types. You must convert explicitly:

```go
var i int = 42
var f float64 = float64(i)   // explicit conversion
var u uint = uint(f)

// string <-> []byte
s := "hello"
b := []byte(s)               // []byte{104, 101, 108, 108, 111}
s2 := string(b)              // "hello"

// int -> string (NOT what you want)
n := 65
fmt.Println(string(n))       // "A" — Unicode code point 65
fmt.Println(fmt.Sprintf("%d", n)) // "65" — what you actually want
```

---

# Key Takeaways

- Every variable has a fixed type set at compile time — no dynamic typing
- `:=` inside functions; `var` at package level or when initializing later
- Zero values — `0`, `0.0`, `""`, `false`, `nil` — no uninitialized variables
- `int`, `float64`, `string`, `bool` — the four types you'll use 90% of the time
- `const` and `iota` — compile-time constants and enum-like sequences
- `_` — blank identifier to discard unwanted values
- Pointers — `&x` takes the address; `*p` dereferences; no pointer arithmetic

---

# What's Next — Episode 3

**Functions, Multiple Returns & Errors**

- Defining functions with `func`
- Multiple return values — a Go superpower
- The `error` interface — how Go handles errors
- `errors.New` and `fmt.Errorf`
- Closures — functions that capture variables
- `defer` — guaranteed cleanup

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
