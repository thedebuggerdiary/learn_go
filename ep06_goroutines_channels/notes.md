# Episode 6 — Goroutines & Channels

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episode 5 — Slices, Maps & Range

---

## Episode Overview

Go was designed with concurrency as a first-class concern. The `go` keyword, channels, and `select` are built into the language — not added as libraries. In this episode we explore goroutines (Go's lightweight threads), channels (typed communication pipes), `sync.WaitGroup`, and `select`.

---

## Section 1: Goroutines

A goroutine is a function that runs concurrently with other goroutines in the same address space. The Go runtime multiplexes goroutines onto OS threads — typically one thread per CPU core.

**Cost:** A goroutine starts with about 2 KB of stack that grows and shrinks dynamically. OS threads start at ~1 MB. You can run millions of goroutines on a single machine.

### Launching a goroutine

```go
func sayHello(name string) {
    fmt.Println("Hello,", name)
}

func main() {
    go sayHello("Alice")
    go sayHello("Bob")
    go sayHello("Carol")
    // Without waiting, main may exit before goroutines run
    time.Sleep(100 * time.Millisecond)
}
```

`go fn(args)` launches `fn(args)` as a new goroutine and **returns immediately**. The goroutine runs concurrently — potentially on a different CPU core.

**The main goroutine:** `main()` itself runs in a goroutine. When it returns, all other goroutines are killed immediately, even if they haven't finished. `time.Sleep` is a crude fix — we'll use `sync.WaitGroup` and channels instead.

### Goroutines vs Python async

In Python, concurrent code must be explicitly marked with `async def` and awaited with `await`. Functions that are not async-aware (like most standard library functions) block the entire event loop.

In Go, any function can be launched as a goroutine with `go`. The runtime handles the scheduling. There is no "colored function" problem — goroutines block the current goroutine, not a global loop.

---

## Section 2: Channels

Channels are typed conduits for communication between goroutines. The channel type `chan T` carries values of type `T`.

### Creating channels

```go
ch := make(chan int)          // unbuffered
chStr := make(chan string, 5) // buffered with capacity 5
```

### Sending and receiving

```go
ch <- 42       // send: blocks until someone receives
v := <-ch      // receive: blocks until someone sends
v, ok := <-ch  // ok is false if channel is closed and empty
```

### Unbuffered channels — synchronous handoff

An unbuffered channel has no storage. A send blocks until a receive is ready, and a receive blocks until a send is ready. This is a synchronous rendezvous:

```go
ch := make(chan int)

go func() {
    fmt.Println("about to send")
    ch <- 42              // blocks until main receives
    fmt.Println("sent")
}()

time.Sleep(100 * time.Millisecond)
fmt.Println("about to receive")
v := <-ch                 // unblocks the goroutine
fmt.Println("received:", v)
```

### Buffered channels — asynchronous

A buffered channel with capacity `n` allows `n` sends before blocking:

```go
ch := make(chan string, 3)

ch <- "first"
ch <- "second"
ch <- "third"
// ch <- "fourth"  // would block: buffer is full

fmt.Println(<-ch)  // first
fmt.Println(<-ch)  // second
fmt.Println(<-ch)  // third
```

### Directional channels

You can restrict a channel to send-only or receive-only in function signatures:

```go
func produce(ch chan<- int) {  // send-only
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)
}

func consume(ch <-chan int) {  // receive-only
    for v := range ch {
        fmt.Println(v)
    }
}

ch := make(chan int, 5)
go produce(ch)
consume(ch)
```

This documents intent and catches direction mistakes at compile time.

---

## Section 3: sync.WaitGroup

`sync.WaitGroup` is the standard tool for waiting for a group of goroutines to finish.

```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)          // increment counter before starting goroutine
    go func(i int) {
        defer wg.Done()  // decrement counter when goroutine finishes
        fmt.Println("worker", i)
    }(i)
}

wg.Wait()  // block until counter reaches zero
fmt.Println("all workers done")
```

**Rules:**
- Call `wg.Add(1)` **before** launching the goroutine
- Call `wg.Done()` via `defer` to ensure it runs even if the goroutine panics
- Do not copy a WaitGroup after first use — pass a pointer if needed

### Fan-out pattern

Launch N goroutines to do N units of work concurrently:

```go
func processURLs(urls []string) []string {
    results := make([]string, len(urls))
    var wg sync.WaitGroup

    for i, url := range urls {
        wg.Add(1)
        go func(i int, url string) {
            defer wg.Done()
            results[i] = fetchStatus(url)
        }(i, url)
    }

    wg.Wait()
    return results
}
```

Writing to `results[i]` is safe here because each goroutine writes to a distinct index. If multiple goroutines write to the same location, you need a mutex or a channel.

---

## Section 4: Channel Patterns

### Generator — produce values lazily

```go
func fibonacci(n int) <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)
        a, b := 0, 1
        for i := 0; i < n; i++ {
            ch <- a
            a, b = b, a+b
        }
    }()
    return ch
}

for v := range fibonacci(10) {
    fmt.Print(v, " ")  // 0 1 1 2 3 5 8 13 21 34
}
```

### Fan-out with result collection

```go
func checkURL(url string, results chan<- string) {
    resp, err := http.Get(url)
    if err != nil {
        results <- fmt.Sprintf("ERROR %s", url)
        return
    }
    resp.Body.Close()
    results <- fmt.Sprintf("%d %s", resp.StatusCode, url)
}

func checkAll(urls []string) {
    results := make(chan string, len(urls))
    for _, url := range urls {
        go checkURL(url, results)
    }
    for range urls {
        fmt.Println(<-results)
    }
}
```

### Pipeline — connect stages with channels

```go
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// Pipeline: generate → square → print
for n := range square(generate(1, 2, 3, 4, 5)) {
    fmt.Print(n, " ")  // 1 4 9 16 25
}
```

---

## Section 5: select

`select` is like a `switch` for channels. It blocks until one of its cases can proceed:

```go
ch1 := make(chan string, 1)
ch2 := make(chan string, 1)

go func() { time.Sleep(50 * time.Millisecond); ch1 <- "one" }()
go func() { time.Sleep(30 * time.Millisecond); ch2 <- "two" }()

select {
case msg := <-ch1:
    fmt.Println("ch1:", msg)
case msg := <-ch2:
    fmt.Println("ch2:", msg)  // this runs first — ch2 was ready sooner
}
```

### Timeout

```go
select {
case result := <-workCh:
    fmt.Println("result:", result)
case <-time.After(2 * time.Second):
    fmt.Println("timed out")
}
```

### Non-blocking send/receive

```go
select {
case ch <- value:
    fmt.Println("sent")
default:
    fmt.Println("channel full, dropping value")
}
```

The `default` case makes `select` non-blocking — it executes if no other case is ready.

### Done channel — cancellation

```go
func worker(done <-chan struct{}) {
    for {
        select {
        case <-done:
            fmt.Println("worker stopping")
            return
        default:
            // do work
        }
    }
}

done := make(chan struct{})
go worker(done)
time.Sleep(100 * time.Millisecond)
close(done)  // broadcast to all goroutines listening on done
```

Closing a channel broadcasts to all receivers simultaneously. Use `chan struct{}` for signal-only channels (struct{} has zero size).

---

## Section 6: Closing Channels

```go
ch := make(chan int, 5)

go func() {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)
}()

for v := range ch {
    fmt.Print(v, " ")  // 0 1 2 3 4
}
// range loop exits when channel is closed and empty
```

**Rules:**
- Only the **sender** should close a channel
- Sending to a closed channel panics
- Receiving from a closed, empty channel returns `(zero, false)`
- Closing a nil channel panics

---

## Section 7: When to Use Mutex vs Channels

Go provides `sync.Mutex` for cases where channels are not the right fit:

```go
type SafeMap struct {
    mu sync.Mutex
    m  map[string]int
}

func (sm *SafeMap) Set(key string, val int) {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    sm.m[key] = val
}

func (sm *SafeMap) Get(key string) (int, bool) {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    v, ok := sm.m[key]
    return v, ok
}
```

Use a **mutex** when:
- Multiple goroutines share a data structure (a cache, a counter)
- You want fine-grained locking per resource

Use **channels** when:
- Goroutines need to communicate results
- You want to pipeline data processing stages
- You're implementing timeouts or cancellation

The Go standard library also provides `sync.RWMutex` (allows concurrent reads), `sync.Once` (run exactly once), and `sync/atomic` for atomic operations on primitive types.

---

## Key Takeaways

- Goroutines cost ~2 KB; use as many as you need with `go fn()`
- Unbuffered channel: synchronous rendezvous — send blocks until receive
- Buffered channel `make(chan T, n)`: send doesn't block until buffer is full
- `sync.WaitGroup`: `Add(1)` before launch, `defer Done()` in goroutine, `Wait()` in caller
- Directional channels: `chan<- T` send-only, `<-chan T` receive-only
- `select`: non-blocking choice across channels; `time.After` for timeouts; `default` for non-blocking
- `close(ch)`: sender closes; `for v := range ch` drains; closing broadcasts to all receivers

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `fatal error: all goroutines are asleep - deadlock!` | Goroutine blocked on send/recv with no partner | Ensure every send has a receiver (or use buffered channel) |
| `send on closed channel` (panic) | Sending after close | Only close from the sender; use done channels for cancellation |
| `sync: WaitGroup is reused before previous Wait has returned` | WaitGroup reused too early | Create a new WaitGroup for each batch |
| Race condition (data race) | Multiple goroutines read/write shared data | Use a channel, mutex, or `sync/atomic` |

---

## Further Reading

- go.dev/blog/concurrency-is-not-parallelism — "Concurrency is not parallelism" (Rob Pike)
- go.dev/blog/pipelines — "Go Concurrency Patterns: Pipelines and cancellation"
- go.dev/doc/articles/race_detector — Using the race detector (`go test -race`)
- pkg.go.dev/sync — sync package: WaitGroup, Mutex, Once
- Episode 7: Real-World Go: Modules, Testing & Building
