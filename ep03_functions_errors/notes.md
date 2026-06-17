# Episode 3 — Functions, Multiple Returns & Errors

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episode 2 — Variables, Types & Zero Values

---

## Episode Overview

In this episode we cover how Go handles functions and errors. Go's approach to error handling — returning error values rather than throwing exceptions — is one of its most distinctive design decisions. We also cover closures, `defer`, and variadic functions.

---

## Section 1: Defining Functions

The basic function syntax:

```go
func functionName(param1 type1, param2 type2) returnType {
    // body
    return value
}
```

Parameters of the same type can share a single type annotation:

```go
func add(a, b int) int {
    return a + b
}

func greet(name, title string) string {
    return fmt.Sprintf("Hello, %s %s!", title, name)
}
```

### Functions with no return value

```go
func printBanner(text string) {
    line := strings.Repeat("-", len(text)+4)
    fmt.Println(line)
    fmt.Printf("| %s |\n", text)
    fmt.Println(line)
}
```

Functions with no return type need no `return` statement (though you can use `return` with no value to exit early).

### Functions are first-class values

Functions can be assigned to variables, passed as arguments, and returned from other functions:

```go
add := func(a, b int) int { return a + b }
fmt.Println(add(3, 4))  // 7

type Predicate func(int) bool
func filter(nums []int, keep Predicate) []int {
    var result []int
    for _, n := range nums {
        if keep(n) {
            result = append(result, n)
        }
    }
    return result
}

evens := filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool { return n%2 == 0 })
fmt.Println(evens) // [2 4 6]
```

---

## Section 2: Multiple Return Values

Go functions can return more than one value. This is idiomatic Go — there is no special syntax needed:

```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

The caller receives both values:

```go
result, err := divide(10, 2)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("10 / 2 = %.2f\n", result)  // 10 / 2 = 5.00
```

**Comparison to other languages:**

Python achieves multiple returns via tuples:
```python
def divide(a, b):
    if b == 0:
        raise ZeroDivisionError("division by zero")
    return a / b  # single value; errors thrown as exceptions
```

Java uses checked exceptions or wrapper types. Go's approach makes errors visible at the call site — you have to decide what to do with them. You cannot accidentally ignore a Go error the way you can silently catch and swallow an exception.

### Ignoring return values

If you don't need a return value, use `_`:

```go
result, _ := divide(10, 2)  // ignoring the error — do this only when you're certain it's safe
```

Leaving `err` unused produces a compile error. Assigning to `_` is the explicit acknowledgment that you are discarding the value.

---

## Section 3: The error Interface

Go's error type is a built-in interface:

```go
type error interface {
    Error() string
}
```

Any type with an `Error() string` method satisfies the `error` interface. `nil` is the zero value of any interface — conventionally, a `nil` error means success.

### errors.New

```go
import "errors"

err := errors.New("something went wrong")
fmt.Println(err)         // something went wrong
fmt.Println(err.Error()) // something went wrong
```

### fmt.Errorf

```go
filename := "config.yaml"
line := 42
err := fmt.Errorf("parse error in %s at line %d", filename, line)
fmt.Println(err) // parse error in config.yaml at line 42
```

### Error wrapping with %w

`fmt.Errorf` with `%w` wraps an existing error so callers can inspect the chain:

```go
original := errors.New("connection refused")
wrapped := fmt.Errorf("connect to database: %w", original)

fmt.Println(wrapped)                          // connect to database: connection refused
fmt.Println(errors.Is(wrapped, original))     // true — unwraps the chain
```

`errors.Is(err, target)` returns true if `err` or any error in its chain equals `target`. This lets you check for specific sentinel errors across layers of wrapping.

### Custom error types

```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

func validateAge(age int) error {
    if age < 0 {
        return &ValidationError{Field: "age", Message: "must be non-negative"}
    }
    return nil
}
```

Use `errors.As` to extract a typed error:

```go
err := validateAge(-1)
var ve *ValidationError
if errors.As(err, &ve) {
    fmt.Println("Field:", ve.Field)  // Field: age
}
```

---

## Section 4: Error Handling Patterns

### The canonical pattern

```go
value, err := someOperation()
if err != nil {
    return nil, fmt.Errorf("someOperation: %w", err)
}
// use value
```

Wrap errors with context as they propagate up the call stack. By the time an error reaches `main`, it should contain enough context to understand exactly what failed.

### log.Fatal

In `main` (not in library code), you can use `log.Fatal`:

```go
func main() {
    data, err := os.ReadFile("config.yaml")
    if err != nil {
        log.Fatal("cannot read config:", err)
        // Prints: 2024/01/01 12:00:00 cannot read config: open config.yaml: no such file or directory
        // Then calls os.Exit(1)
    }
    _ = data
}
```

### Sentinel errors

Sentinel errors are package-level error values that callers check against:

```go
var ErrNotFound = errors.New("not found")
var ErrUnauthorized = errors.New("unauthorized")

func findUser(id int) (*User, error) {
    // ...
    if id == 0 {
        return nil, ErrNotFound
    }
    // ...
}

user, err := findUser(0)
if errors.Is(err, ErrNotFound) {
    fmt.Println("user does not exist")
}
```

---

## Section 5: Named Return Values

Named return values give the return variables names in the function signature:

```go
func minMax(nums []int) (min, max int) {
    min, max = nums[0], nums[0]
    for _, n := range nums[1:] {
        if n < min {
            min = n
        }
        if n > max {
            max = n
        }
    }
    return // naked return — returns the named variables
}
```

Named returns serve two purposes:
1. **Documentation** — callers can see what each return value represents
2. **Naked returns** — `return` with no arguments returns the current values of the named variables

Use named returns judiciously. Naked returns in long functions make the code harder to follow. A common pattern is to use named returns for documentation but explicit `return` statements in the body.

---

## Section 6: Variadic Functions

A variadic parameter (`...T`) accepts zero or more arguments of type `T`. It is always the last parameter.

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

fmt.Println(sum())          // 0
fmt.Println(sum(1))         // 1
fmt.Println(sum(1, 2, 3))   // 6
```

Inside the function, `nums` is a `[]int`. You can spread a slice with `...`:

```go
nums := []int{1, 2, 3, 4, 5}
fmt.Println(sum(nums...))  // 15
```

Many standard library functions are variadic: `fmt.Println`, `fmt.Printf`, `fmt.Errorf`, `append`.

---

## Section 7: Closures

A closure is an anonymous function that captures variables from its enclosing scope. The captured variables are shared between the closure and the enclosing function — they outlive the enclosing function's stack frame.

```go
func makeAdder(n int) func(int) int {
    return func(x int) int {
        return x + n  // captures n from makeAdder's scope
    }
}

add5 := makeAdder(5)
add10 := makeAdder(10)

fmt.Println(add5(3))   // 8
fmt.Println(add10(3))  // 13
```

### Counter example

```go
func makeCounter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

c1 := makeCounter()
c2 := makeCounter()

fmt.Println(c1(), c1(), c1())  // 1 2 3
fmt.Println(c2(), c2())        // 1 2 — independent from c1
```

### Common pitfall: loop variable capture

```go
// BUG: all closures capture the same loop variable
funcs := make([]func(), 3)
for i := 0; i < 3; i++ {
    funcs[i] = func() { fmt.Println(i) }
}
funcs[0]()  // 3 (not 0!)
funcs[1]()  // 3
funcs[2]()  // 3

// FIX 1: shadow the loop variable
for i := 0; i < 3; i++ {
    i := i  // new variable i scoped to this iteration
    funcs[i] = func() { fmt.Println(i) }
}

// FIX 2: pass as parameter
for i := 0; i < 3; i++ {
    funcs[i] = func(i int) func() {
        return func() { fmt.Println(i) }
    }(i)
}
```

Note: Go 1.22+ changed loop semantics — each iteration of a `for` loop creates a new variable, so this pitfall no longer applies in Go 1.22+. But understanding it helps when reading older code.

---

## Section 8: defer

`defer` schedules a function call to execute just before the surrounding function returns. Deferred calls run even if the function panics.

```go
func processFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // this runs when processFile returns, no matter what

    // process file ...
    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
        fmt.Println(scanner.Text())
    }
    return scanner.Err()
}
```

### Multiple defers

Multiple defers execute in LIFO (last-in, first-out) order — like a stack:

```go
func example() {
    defer fmt.Println("first defer — runs last")
    defer fmt.Println("second defer — runs second")
    defer fmt.Println("third defer — runs first")
    fmt.Println("function body")
}
// Output:
// function body
// third defer — runs first
// second defer — runs second
// first defer — runs last
```

### defer with arguments

Defer arguments are evaluated **when the defer statement executes**, not when the deferred function runs:

```go
x := 10
defer fmt.Println("x =", x)  // evaluates x now: prints "x = 10"
x = 20
// Output: x = 10 (not 20)
```

### Common defer patterns

```go
// Mutex unlock
mu.Lock()
defer mu.Unlock()

// HTTP response body close
resp, err := http.Get(url)
if err != nil { ... }
defer resp.Body.Close()

// Timing
start := time.Now()
defer func() {
    fmt.Println("elapsed:", time.Since(start))
}()
```

---

## Key Takeaways

- `func name(a, b int) (int, error)` — multiple return values are idiomatic
- `error` interface — just `Error() string`; `nil` means success
- `errors.New` / `fmt.Errorf("context: %w", err)` — create and wrap errors
- `if err != nil { return ..., fmt.Errorf("...: %w", err) }` — propagate errors with context
- `errors.Is` / `errors.As` — inspect wrapped error chains
- `defer f.Close()` — guaranteed cleanup; runs at function exit in LIFO order
- Closures capture variables from their enclosing scope
- `nums ...int` — variadic; call with `slice...` to spread a slice

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `err declared but not used` | Error not checked | Always handle or explicitly discard with `_` |
| `multiple-value in single-value context` | Forgot to capture both return values | `result, err := fn()` |
| `cannot use nil as error value` | Wrong nil check | Compare the `error` interface itself: `if err != nil` |

---

## Further Reading

- go.dev/blog/error-handling-and-go — Go team's error handling article
- go.dev/blog/defer-panic-and-recover — defer, panic, and recover
- pkg.go.dev/errors — errors package documentation
- Episode 4: Structs, Methods & Interfaces
