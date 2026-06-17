---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Slices, Maps & Range
### Episode 5 — Go from Scratch
**The Debugger Diary**

---

# Arrays vs Slices

```go
// Array — fixed length, part of the type
var arr [3]int = [3]int{1, 2, 3}
arr2 := [3]int{4, 5, 6}

// Slice — dynamic length, backed by an array
s := []int{1, 2, 3}
s = append(s, 4, 5)
fmt.Println(s) // [1 2 3 4 5]
```

**Arrays** are rarely used directly. **Slices** are Go's dynamic list — you use them everywhere. Think of a slice as a view into an underlying array, with a length and a capacity.

---

# Creating Slices

```go
// Literal
s := []int{1, 2, 3}

// make(type, len, cap) — pre-allocate
s2 := make([]int, 5)        // [0 0 0 0 0], len=5, cap=5
s3 := make([]int, 0, 10)    // [], len=0, cap=10 — pre-allocated, no elements yet

// nil slice — zero value, safe to append
var s4 []int
fmt.Println(s4 == nil) // true
s4 = append(s4, 1)
```

`make([]int, 0, n)` is the idiomatic way to pre-allocate a slice when you know the final size — avoids repeated allocations during `append`.

---

# append and len / cap

```go
s := []int{1, 2, 3}
fmt.Println(len(s), cap(s))  // 3 3

s = append(s, 4)
fmt.Println(len(s), cap(s))  // 4 6  (Go doubled capacity)

s = append(s, 5, 6, 7)
fmt.Println(s)               // [1 2 3 4 5 6 7]

// Append a slice to a slice
other := []int{8, 9}
s = append(s, other...)
fmt.Println(s)               // [1 2 3 4 5 6 7 8 9]
```

`append` returns a new slice. Always assign the result back: `s = append(s, val)`.

---

# Slicing a Slice

```go
s := []int{0, 1, 2, 3, 4, 5}

s[1:4]   // [1 2 3]   — from index 1 (inclusive) to 4 (exclusive)
s[:3]    // [0 1 2]   — from start to 3
s[3:]    // [3 4 5]   — from 3 to end
s[:]     // [0 1 2 3 4 5] — full slice

// IMPORTANT: sub-slices share the underlying array
a := s[1:4]
a[0] = 99
fmt.Println(s)  // [0 99 2 3 4 5] — s was modified!

// Use copy() to get an independent copy
b := make([]int, 3)
copy(b, s[1:4])
b[0] = 0
fmt.Println(s)  // unchanged
```

---

# Maps

A map is an unordered collection of key-value pairs.

```go
// make
m := make(map[string]int)
m["alice"] = 30
m["bob"] = 25

// literal
scores := map[string]int{
    "alice": 95,
    "bob":   87,
    "carol": 92,
}

// Read
fmt.Println(scores["alice"])  // 95
fmt.Println(scores["dave"])   // 0 — zero value for missing key
```

---

# Maps — Comma-ok Idiom

```go
scores := map[string]int{"alice": 95, "bob": 87}

// Distinguish "key missing" from "value is 0"
score, ok := scores["alice"]
fmt.Println(score, ok)   // 95 true

score, ok = scores["dave"]
fmt.Println(score, ok)   // 0 false

// Delete a key
delete(scores, "bob")

// Check length
fmt.Println(len(scores))  // 1
```

Always use the comma-ok form when the zero value is a valid stored value (e.g., `map[string]int` where 0 is meaningful).

---

# Range — Iterating Collections

```go
// Range over a slice
nums := []int{10, 20, 30}
for i, v := range nums {
    fmt.Printf("[%d]=%d\n", i, v)
}

// Discard the index
for _, v := range nums {
    fmt.Println(v)
}

// Range over a map (order is random)
m := map[string]int{"a": 1, "b": 2}
for k, v := range m {
    fmt.Printf("%s → %d\n", k, v)
}

// Range over a string (yields runes, not bytes)
for i, r := range "Hello, 世界" {
    fmt.Printf("%d: %c\n", i, r)
}
```

---

# Range — Advanced

```go
// Range over an integer (Go 1.22+)
for i := range 5 {
    fmt.Print(i, " ")  // 0 1 2 3 4
}

// Range over a channel (blocks until channel closed)
ch := make(chan int, 3)
ch <- 1; ch <- 2; ch <- 3
close(ch)
for v := range ch {
    fmt.Print(v, " ")  // 1 2 3
}
```

---

# Practical Example — Employee Query

```go
type Employee struct {
    Name   string
    Dept   string
    Salary int
}

employees := []Employee{
    {"Alice", "Engineering", 95000},
    {"Bob", "Marketing", 72000},
    {"Carol", "Engineering", 88000},
}

// Group by department
byDept := make(map[string][]Employee)
for _, e := range employees {
    byDept[e.Dept] = append(byDept[e.Dept], e)
}

for dept, members := range byDept {
    fmt.Printf("%s: %d employees\n", dept, len(members))
}
```

---

# Key Takeaways

- Use **slices**, not arrays — slices are dynamic, arrays are fixed
- `make([]T, len, cap)` — pre-allocate; `append(s, v)` — always assign back
- Sub-slices share memory — use `copy()` when you need independence
- Maps: `make(map[K]V)` or literal; comma-ok `v, ok := m[k]` to detect missing keys
- `delete(m, k)` removes a key; `len(m)` returns the count
- `range` works on slices, maps, strings, channels, and integers (1.22+)
- Range over a string yields `(byteIndex, rune)` — not bytes

---

# What's Next — Episode 6

**Goroutines & Channels — Concurrency Made Simple**

- Why goroutines instead of threads
- `go` keyword — launch a goroutine in one word
- Channels — typed pipes between goroutines
- Buffered vs unbuffered channels
- `select` — wait on multiple channels
- `sync.WaitGroup` — wait for goroutines to finish

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
