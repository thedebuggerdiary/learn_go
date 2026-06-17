# Episode 5 — Slices, Maps & Range

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episode 4 — Structs, Methods & Interfaces

---

## Episode Overview

Slices and maps are the two collection types you will use in almost every Go program. In this episode we cover how they work under the hood, the common operations, and the `range` keyword for iteration. We also build a practical employee dataset query as the episode demo.

---

## Section 1: Arrays

Arrays are the foundation of slices, but rarely used directly.

```go
// Fixed-length array — length is part of the type
var a [3]int
a[0] = 1
a[1] = 2
a[2] = 3

// Literal
b := [3]int{4, 5, 6}

// Let the compiler count
c := [...]int{7, 8, 9}  // [3]int

fmt.Println(len(a))  // 3
```

**Why arrays are rarely used:**
- `[3]int` and `[4]int` are different types — you cannot pass one where the other is expected
- Arrays are values — passing `[1000]int` to a function copies all 1000 elements
- Slices are more flexible and are idiomatic Go

---

## Section 2: Slices

A slice is a descriptor of a contiguous segment of an underlying array. It has three components:
- **Pointer** — to the first element visible through the slice
- **Length** — number of elements
- **Capacity** — number of elements in the underlying array from the slice's start

```
Underlying array: [0, 1, 2, 3, 4, 5]
                   ^           ^
Slice:         ptr=0  len=4  cap=6
               gives view: [0, 1, 2, 3]
```

### Creating slices

```go
// Slice literal — creates both slice and underlying array
s := []int{1, 2, 3, 4, 5}
fmt.Println(len(s), cap(s))  // 5 5

// make([]T, len) — zero-filled
s2 := make([]int, 5)
fmt.Println(s2)  // [0 0 0 0 0]

// make([]T, len, cap) — pre-allocated
s3 := make([]int, 0, 10)
fmt.Println(len(s3), cap(s3))  // 0 10

// nil slice — zero value
var s4 []int
fmt.Println(s4 == nil, len(s4), cap(s4))  // true 0 0
```

A nil slice is safe to use with `append`, `len`, `copy`, and `range`.

### append

```go
s := []int{1, 2, 3}
s = append(s, 4)       // [1 2 3 4]
s = append(s, 5, 6)    // [1 2 3 4 5 6]

other := []int{7, 8, 9}
s = append(s, other...) // [1 2 3 4 5 6 7 8 9]
```

When `append` exceeds capacity, Go allocates a new, larger underlying array and copies the elements. The old array is eventually garbage collected. The growth strategy is approximately doubling (actual behavior is implementation-defined).

Always assign the return value: `s = append(s, v)`. The original slice descriptor may point to a different array after a grow.

### Slicing

```go
s := []int{0, 1, 2, 3, 4, 5}

fmt.Println(s[1:4])   // [1 2 3]
fmt.Println(s[:3])    // [0 1 2]
fmt.Println(s[3:])    // [3 4 5]
fmt.Println(s[:])     // [0 1 2 3 4 5]
```

**Shared backing array:** Sub-slices share memory with the original. Modifying one affects the other:

```go
a := []int{1, 2, 3, 4, 5}
b := a[1:4]        // [2 3 4]
b[0] = 99
fmt.Println(a)     // [1 99 3 4 5] — a was modified!
```

Use `copy` to make an independent copy:

```go
src := []int{1, 2, 3, 4, 5}
dst := make([]int, 3)
n := copy(dst, src[1:4])
fmt.Println(dst, n)  // [2 3 4] 3

dst[0] = 99
fmt.Println(src)     // [1 2 3 4 5] — unchanged
```

### Common slice patterns

**Remove element at index i:**
```go
s = append(s[:i], s[i+1:]...)
```

**Insert element at index i:**
```go
s = append(s[:i+1], s[i:]...)
s[i] = val
```

**Filter in place (no allocation):**
```go
n := 0
for _, v := range s {
    if keep(v) {
        s[n] = v
        n++
    }
}
s = s[:n]
```

**2D slice:**
```go
matrix := make([][]int, 3)
for i := range matrix {
    matrix[i] = make([]int, 4)
}
matrix[1][2] = 42
```

---

## Section 3: Maps

A map is an unordered collection of key-value pairs implemented as a hash table.

### Creating maps

```go
// make — empty map, ready to use
m := make(map[string]int)

// Literal
scores := map[string]int{
    "alice": 95,
    "bob":   87,
    "carol": 92,
}

// nil map — reading returns zero values, writing panics!
var m2 map[string]int
_ = m2["key"]     // 0 — safe to read
// m2["key"] = 1  // panic: assignment to entry in nil map
```

Always initialize with `make` or a literal before writing.

### Reading

```go
score := scores["alice"]     // 95
missing := scores["dave"]    // 0 — zero value, not an error

// Comma-ok idiom — distinguish missing from zero
score, ok := scores["alice"]
fmt.Println(score, ok)   // 95 true

score, ok = scores["dave"]
fmt.Println(score, ok)   // 0 false
```

### Writing and deleting

```go
scores["dave"] = 78   // add
scores["alice"] = 96  // update

delete(scores, "bob")  // remove; no-op if key doesn't exist

fmt.Println(len(scores))  // 3
```

### Map iteration

```go
for k, v := range scores {
    fmt.Printf("%s: %d\n", k, v)
}
```

Map iteration order is **deliberately random** in Go. Never rely on it. To iterate in a consistent order, sort the keys first:

```go
keys := make([]string, 0, len(scores))
for k := range scores {
    keys = append(keys, k)
}
sort.Strings(keys)
for _, k := range keys {
    fmt.Printf("%s: %d\n", k, scores[k])
}
```

### Valid key types

Map keys must be comparable (support `==`). This includes all primitive types, strings, pointers, structs with all comparable fields. Slices, maps, and functions cannot be map keys.

### Grouping with maps

```go
words := []string{"apple", "banana", "avocado", "blueberry", "cherry"}

byLetter := make(map[rune][]string)
for _, w := range words {
    first := rune(w[0])
    byLetter[first] = append(byLetter[first], w)
}

fmt.Println(byLetter['a'])  // [apple avocado]
fmt.Println(byLetter['b'])  // [banana blueberry]
```

---

## Section 4: Range

`range` iterates over slices, arrays, maps, strings, channels, and (Go 1.22+) integers.

### Range over slice

```go
s := []string{"a", "b", "c"}

for i, v := range s {
    fmt.Println(i, v)  // 0 a, 1 b, 2 c
}

// Just the index
for i := range s {
    fmt.Println(i)
}

// Just the value
for _, v := range s {
    fmt.Println(v)
}
```

### Range over map

```go
m := map[string]int{"x": 1, "y": 2}
for k, v := range m {
    fmt.Println(k, v)  // order varies
}
for k := range m {
    fmt.Println(k)     // keys only
}
```

### Range over string

Range over a string yields `(byte index, rune)` pairs:

```go
for i, r := range "Hello, 世界" {
    fmt.Printf("index %d: %c (U+%04X)\n", i, r, r)
}
// index 0: H (U+0048)
// index 7: 世 (U+4E16)  ← byte index 7, not character index 7
// index 10: 界 (U+754C)
```

If you need byte-by-byte iteration, index the string directly: `s[i]`.

### Range over integer (Go 1.22+)

```go
for i := range 5 {
    fmt.Print(i, " ")  // 0 1 2 3 4
}
```

### Range over channel

```go
ch := make(chan int, 3)
ch <- 10; ch <- 20; ch <- 30
close(ch)

for v := range ch {
    fmt.Println(v)  // 10 20 30
}
```

---

## Section 5: Demo — Employee Dataset Query

```go
package main

import (
    "fmt"
    "sort"
)

type Employee struct {
    Name   string
    Dept   string
    Salary int
}

func main() {
    employees := []Employee{
        {"Alice", "Engineering", 95000},
        {"Bob", "Marketing", 72000},
        {"Carol", "Engineering", 88000},
        {"Dave", "Marketing", 68000},
        {"Eve", "Engineering", 102000},
        {"Frank", "HR", 65000},
    }

    // Group by department
    byDept := make(map[string][]Employee)
    for _, e := range employees {
        byDept[e.Dept] = append(byDept[e.Dept], e)
    }

    // Average salary per department (sorted)
    depts := make([]string, 0, len(byDept))
    for d := range byDept {
        depts = append(depts, d)
    }
    sort.Strings(depts)

    for _, dept := range depts {
        members := byDept[dept]
        total := 0
        for _, e := range members {
            total += e.Salary
        }
        avg := total / len(members)
        fmt.Printf("%-15s %d employees  avg salary $%d\n", dept, len(members), avg)
    }
}
```

Output:
```
Engineering     3 employees  avg salary $95000
HR              1 employees  avg salary $65000
Marketing       2 employees  avg salary $70000
```

---

## Key Takeaways

- Use slices, not arrays — `[]int`, not `[3]int`
- `make([]T, 0, n)` pre-allocates; `append(s, v)` grows and must be assigned back
- Sub-slices share the backing array — use `copy()` for independence
- Map zero value is nil — initialize with `make` or literal before writing
- `v, ok := m[k]` — comma-ok detects missing keys vs zero values
- `delete(m, k)` removes; map iteration order is random — sort keys if order matters
- `range` works on slices, maps, strings (yields runes), channels, and integers (1.22+)

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `assignment to entry in nil map` | Writing to an uninitialized map | Initialize with `make(map[K]V)` |
| `slice bounds out of range` | Index out of range | Check `len(s)` before indexing |
| `append result not used` | Forgot to assign back | `s = append(s, v)` |
| Unexpected map mutation via sub-slice | Shared backing array | Use `copy()` |

---

## Further Reading

- go.dev/blog/slices-intro — "Go Slices: usage and internals"
- go.dev/blog/maps — "Go maps in action"
- pkg.go.dev/sort — sort package for sorting slices and maps
- Episode 6: Goroutines & Channels
