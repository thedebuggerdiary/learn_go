# Episode 2 — Variables, Types & Zero Values

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episode 1 — Setup & Hello World

---

## Episode Overview

In this episode we explore Go's type system. Go is statically typed — every variable has a type that is fixed at compile time. We cover two ways to declare variables (`var` and `:=`), Go's built-in primitive types, the concept of zero values, constants, `iota`, and a first look at pointers.

---

## Section 1: Static Typing vs Dynamic Typing

In Python, you can reassign a variable to a different type at any point:

```python
x = 42
x = "hello"  # valid — x now holds a string
x = [1, 2, 3]  # valid — x now holds a list
```

In Go, the type of a variable is determined when it is declared and cannot change:

```go
x := 42
// x = "hello"  // compile error: cannot use "hello" (untyped string constant) as int value in assignment
```

This is not a limitation — it is a feature. The Go compiler catches type mismatches before the program runs. In a large codebase, this eliminates an entire class of bugs that Python developers have to find through testing or runtime crashes.

**Type hints vs actual types:**
Python type hints (`x: int = 42`) are just annotations — they are ignored at runtime unless you run a separate tool like `mypy`. In Go, types are enforced by the compiler on every build.

---

## Section 2: var — Explicit Variable Declaration

The `var` keyword declares a variable with an explicit type:

```go
var name string  = "Alice"
var age  int     = 30
var pi   float64 = 3.14159
var ok   bool    = true
```

You can declare multiple variables in a block:

```go
var (
    host    string = "localhost"
    port    int    = 8080
    debug   bool   = false
)
```

`var` is used:
- At **package level** (outside any function) — `:=` is not allowed outside functions
- Inside functions when you want to declare a variable without initializing it yet
- When the zero value is the desired initial value

```go
var count int  // count == 0
count++
fmt.Println(count) // 1
```

---

## Section 3: := — Short Variable Declaration

The short variable declaration operator `:=` is the idiomatic way to declare variables inside functions. It infers the type from the right-hand side:

```go
name := "Alice"    // string
age  := 30         // int
pi   := 3.14       // float64
ok   := true       // bool
nums := []int{1, 2, 3}  // []int
```

**Rules for :=**
- Only valid **inside** a function body
- Must declare at least one **new** variable on the left side
- Cannot be used to change the type of an existing variable

```go
x := 10
x := 20  // compile error: no new variables on left side of :=
x = 20   // valid: assignment (not declaration) — x already exists
```

**Comparison:**
```python
# Python
name = "Alice"       # no type, dynamically inferred at runtime
name: str = "Alice"  # annotation, not enforced
```
```go
// Go
name := "Alice"       // type is string, fixed at compile time
```

---

## Section 4: Zero Values

One of Go's most important design decisions: **every variable has a well-defined zero value**. When you declare a variable without initializing it, it automatically holds the zero value for its type. There are no uninitialized variables in Go.

| Type | Zero value |
|------|-----------|
| `int`, `int8`, `int16`, `int32`, `int64` | `0` |
| `uint`, `uint8`, `uint16`, `uint32`, `uint64` | `0` |
| `float32`, `float64` | `0.0` |
| `string` | `""` (empty string) |
| `bool` | `false` |
| Pointer (`*T`) | `nil` |
| Slice (`[]T`) | `nil` |
| Map (`map[K]V`) | `nil` |
| Interface | `nil` |
| Struct | All fields set to their zero values |

```go
var i int
var f float64
var s string
var b bool
var p *int

fmt.Printf("int:    %v\n", i)  // 0
fmt.Printf("float:  %v\n", f)  // 0
fmt.Printf("string: %q\n", s)  // ""
fmt.Printf("bool:   %v\n", b)  // false
fmt.Printf("ptr:    %v\n", p)  // <nil>
```

**Why this matters:** In C, an uninitialized variable holds whatever garbage happened to be in memory. In Go, the zero value is a deliberate design decision — many types (slices, maps, sync primitives) are usable in their zero state without explicit initialization.

---

## Section 5: Primitive Types

### Integer types

```go
var i   int    = 42       // 32- or 64-bit depending on OS (use this by default)
var i8  int8   = 127      // -128 to 127
var i16 int16  = 32767
var i32 int32  = 2147483647
var i64 int64  = 9223372036854775807

var u   uint   = 42       // unsigned int
var u8  uint8  = 255      // same as byte
var u16 uint16 = 65535
var u32 uint32 = 4294967295
var u64 uint64 = 18446744073709551615

var b byte = 255           // alias for uint8, used for raw bytes
var r rune = 'A'           // alias for int32, used for Unicode code points
```

Use `int` for general-purpose integer work. Use sized types only when interoperating with binary protocols, C libraries, or when memory layout matters.

### Float types

```go
var f32 float32 = 3.14
var f64 float64 = 3.141592653589793
```

Always use `float64` unless you have a specific reason not to. `float64` is the default numeric type for untyped float constants and provides much better precision.

### String type

Strings in Go are immutable sequences of bytes (UTF-8 encoded). A `string` value holds a pointer to the byte data and a length.

```go
s := "Hello, 世界"
fmt.Println(len(s))         // 13 — byte count, not character count!
fmt.Println([]rune(s))      // convert to rune slice for character iteration

for i, r := range s {
    fmt.Printf("%d: %c (%d)\n", i, r, r)
}
```

### Bool type

```go
var a bool = true
var b bool = false

// Logical operators
fmt.Println(a && b)  // false
fmt.Println(a || b)  // true
fmt.Println(!a)      // false
```

Go does not treat `0`, `""`, or `nil` as false. Only `false` is false.

---

## Section 6: Type Inference

When you use `:=`, the compiler infers the type from the literal on the right:

```go
i := 42          // int  (untyped integer constant defaults to int)
f := 3.14        // float64
c := 0.867 + 0.5i // complex128
s := "hello"     // string
b := true        // bool
```

The type is fixed at compile time — inference just saves you from writing it explicitly. You can verify with `%T`:

```go
fmt.Printf("%T\n", 42)    // int
fmt.Printf("%T\n", 3.14)  // float64
fmt.Printf("%T\n", "hi")  // string
```

**Typed vs untyped constants:**

```go
const x = 42     // untyped — can be used as int, int64, float64, etc.
const y int = 42 // typed — only usable as int
```

Untyped constants are more flexible and are the idiomatic choice.

---

## Section 7: Constants and iota

### const

Constants are values known at compile time. They cannot be reassigned.

```go
const Pi     = 3.14159265358979323846
const MaxConnections = 100
const AppName = "MyApp"
const EnableLogging = true
```

Constants can be grouped:

```go
const (
    StatusOK       = 200
    StatusNotFound = 404
    StatusError    = 500
)
```

### iota — enum-like constants

`iota` is a special identifier available in `const` blocks. It starts at 0 and increments by 1 for each constant in the block.

```go
type Weekday int

const (
    Sunday    Weekday = iota // 0
    Monday                   // 1
    Tuesday                  // 2
    Wednesday                // 3
    Thursday                 // 4
    Friday                   // 5
    Saturday                 // 6
)
```

You can use expressions with iota:

```go
type ByteSize float64

const (
    _           = iota             // ignore first value
    KB ByteSize = 1 << (10 * iota) // 1024
    MB                             // 1048576
    GB                             // 1073741824
    TB                             // 1099511627776
)
```

---

## Section 8: Multiple Assignment and the Blank Identifier

### Multiple assignment

```go
var x, y int = 1, 2

a, b := "hello", true

// Swap without a temporary variable
a, b = b, a
```

### Blank identifier _

`_` discards a value. Go's compiler treats an unused variable as an error, but you can discard values you don't need:

```go
// os.Open returns (*File, error)
file, _ := os.Open("data.txt")  // ignore the error (don't do this in production!)

// Range returns index and value
for _, v := range []int{1, 2, 3} {
    fmt.Println(v)  // we don't need the index
}
```

---

## Section 9: Pointers

A pointer holds the memory address of a value. In Go, pointers are safe — you cannot do pointer arithmetic.

### Taking the address: &

```go
x := 42
p := &x         // p is of type *int — "pointer to int"
fmt.Println(p)  // 0xc0000b4008 (some memory address)
```

### Dereferencing: *

```go
fmt.Println(*p)  // 42 — read the value at the address
*p = 100         // write through the pointer
fmt.Println(x)   // 100 — x was modified via p
```

### new()

`new(T)` allocates memory for a zero value of type `T` and returns a `*T`:

```go
p := new(int)    // *int, pointing to 0
*p = 42
fmt.Println(*p)  // 42
```

### When to use pointers

- Passing a value to a function so the function can modify it
- Avoiding copying large structs (covered in Episode 4: pointer receivers)
- Representing optional values (`nil` means "not set")

```go
func increment(n *int) {
    *n++
}

count := 10
increment(&count)
fmt.Println(count)  // 11
```

**Go does not have pointer arithmetic** — you cannot do `p + 1` to advance to the next element. Use slices instead (Episode 5).

---

## Key Takeaways

- Go is statically typed — every variable has a fixed type set at compile time
- `var name string = "Alice"` — explicit; `:= ` — short form with inference (use this inside functions)
- Zero values — `0`, `0.0`, `""`, `false`, `nil` — every variable is initialized
- `int`, `float64`, `string`, `bool` — the four types you use 90% of the time
- `const` — compile-time constants; `iota` — auto-incrementing values for enum-like sequences
- `_` — blank identifier to discard unwanted values
- `&x` — address of x; `*p` — value at the address p points to; no pointer arithmetic

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `declared and not used: x` | Variable declared but never read | Use `_` or actually use the variable |
| `cannot use "hello" as int` | Type mismatch | Convert explicitly: `int(x)` or use the correct type |
| `undefined: x` | Variable used outside its scope | Move declaration to the right scope |
| `:= not in function body` | `:=` used at package level | Use `var` for package-level declarations |
| `cannot take the address of 42` | Literal has no address | Assign to a variable first: `x := 42; p := &x` |

---

## Further Reading

- go.dev/ref/spec#Types — Go language spec: types
- go.dev/ref/spec#Constants — Go language spec: constants and iota
- go.dev/blog/constants — "Constants" blog post by the Go team
- Episode 3: Functions, Multiple Returns & Errors
