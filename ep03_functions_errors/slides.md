---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Functions, Multiple Returns & Errors
### Episode 3 — Go from Scratch
**The Debugger Diary**

---

# Defining Functions

```go
func add(a int, b int) int {
    return a + b
}

// Parameters of the same type can share a type annotation
func add(a, b int) int {
    return a + b
}

// Call it
result := add(3, 4)
fmt.Println(result) // 7
```

Functions are first-class values in Go — you can pass them as arguments, return them, and store them in variables.

---

# Multiple Return Values

Go functions can return more than one value. This is how Go handles errors without exceptions.

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
    return
}
fmt.Printf("10 / 2 = %.2f\n", result)
```

The second return value is an `error`. `nil` means success.

---

# The error Interface

```go
type error interface {
    Error() string
}
```

That's the entire `error` interface — just one method. Any type that implements `Error() string` satisfies it.

**Creating errors:**

```go
// Simple error
err := errors.New("something went wrong")

// Formatted error with context
err = fmt.Errorf("open file %s: %w", filename, originalErr)
```

`%w` wraps the original error — callers can unwrap it with `errors.Is` and `errors.As`.

---

# Error Handling Pattern

```go
func readFile(path string) ([]byte, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("readFile: %w", err)
    }
    return data, nil
}

func main() {
    data, err := readFile("config.txt")
    if err != nil {
        fmt.Fprintln(os.Stderr, "error:", err)
        os.Exit(1)
    }
    fmt.Println(string(data))
}
```

Check errors immediately. Do not ignore them.

---

# Named Return Values

```go
func minMax(nums []int) (min, max int) {
    min, max = nums[0], nums[0]
    for _, n := range nums {
        if n < min { min = n }
        if n > max { max = n }
    }
    return // "naked return" — returns min and max
}

lo, hi := minMax([]int{3, 1, 4, 1, 5, 9, 2, 6})
fmt.Println(lo, hi) // 1 9
```

Named returns document what a function returns. Use sparingly — naked returns in long functions hurt readability.

---

# Variadic Functions

A variadic function accepts any number of arguments of the same type:

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

fmt.Println(sum(1, 2, 3))         // 6
fmt.Println(sum(1, 2, 3, 4, 5))   // 15

// Spread a slice
nums := []int{1, 2, 3}
fmt.Println(sum(nums...))          // 6
```

`fmt.Println`, `fmt.Printf`, and `append` are all variadic.

---

# Closures

A closure is a function that captures variables from its enclosing scope:

```go
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

counter := makeCounter()
fmt.Println(counter()) // 1
fmt.Println(counter()) // 2
fmt.Println(counter()) // 3
```

Each call to `makeCounter()` creates an independent `count` variable. The returned function holds a reference to it — that is the closure.

---

# defer

`defer` schedules a function call to run when the surrounding function returns, regardless of how it returns (normal return, early return, panic):

```go
func writeFile(path, content string) error {
    f, err := os.Create(path)
    if err != nil {
        return err
    }
    defer f.Close()  // guaranteed to run when writeFile returns

    _, err = fmt.Fprintln(f, content)
    return err
}
```

`defer` is the idiomatic Go replacement for `finally` in Java/Python. Multiple defers run in LIFO (last-in, first-out) order.

---

# Functions as Values

```go
// Function type
type transformer func(int) int

func apply(nums []int, fn transformer) []int {
    result := make([]int, len(nums))
    for i, n := range nums {
        result[i] = fn(n)
    }
    return result
}

doubled := apply([]int{1, 2, 3}, func(n int) int { return n * 2 })
fmt.Println(doubled) // [2 4 6]

squared := apply([]int{1, 2, 3}, func(n int) int { return n * n })
fmt.Println(squared) // [1 4 9]
```

---

# Key Takeaways

- `func name(params) returnType { }` — basic function signature
- Multiple return values — the standard Go way to return results and errors
- `error` interface — just `Error() string`; `nil` means no error
- `errors.New` / `fmt.Errorf("%w", err)` — creating and wrapping errors
- `if err != nil { }` — check errors immediately after every call that can fail
- `defer f.Close()` — guaranteed cleanup, regardless of how the function exits
- Closures — functions capture variables from their enclosing scope
- Functions are first-class values — pass them, return them, store them

---

# What's Next — Episode 4

**Structs, Methods & Interfaces**

- `struct` — grouping related data (Go's answer to classes)
- Methods — functions with a receiver
- Value receivers vs pointer receivers
- Interfaces — implicit satisfaction, duck typing
- Embedding — Go's alternative to inheritance

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
