---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Goroutines & Channels
### Concurrency Made Simple — Episode 6
**The Debugger Diary**

---

# Why Goroutines?

```python
# Python — async requires explicit async/await everywhere
async def fetch(url):
    async with aiohttp.ClientSession() as session:
        async with session.get(url) as resp:
            return await resp.text()

async def main():
    results = await asyncio.gather(fetch(u1), fetch(u2), fetch(u3))
```

```go
// Go — same concurrency with the regular function style
func fetch(url string) string {
    resp, _ := http.Get(url)
    defer resp.Body.Close()
    body, _ := io.ReadAll(resp.Body)
    return string(body)
}
// Launch concurrently with just one word: go
go fetch(url)
```

Go functions don't need to be marked `async`. Concurrency is a runtime concern, not a syntax concern.

---

# Goroutines

A goroutine is a lightweight thread managed by the Go runtime. It costs about **2 KB** of stack (vs ~1 MB for OS threads) — you can have millions of them.

```go
func sayHello(name string) {
    fmt.Println("Hello,", name)
}

func main() {
    go sayHello("Alice")  // launches a goroutine
    go sayHello("Bob")
    go sayHello("Carol")

    time.Sleep(100 * time.Millisecond)  // wait (crude — we'll fix this)
}
```

`go fn()` launches `fn` as a goroutine and **returns immediately**. The goroutine runs concurrently.

---

# Channels — Typed Pipes

Channels let goroutines communicate safely without shared memory.

```go
// Create a channel that carries ints
ch := make(chan int)

// Send: ch <- value (blocks until someone receives)
go func() {
    ch <- 42
}()

// Receive: v := <-ch (blocks until someone sends)
v := <-ch
fmt.Println(v)  // 42
```

Channels synchronize goroutines — the send blocks until the receive is ready, and vice versa.

---

# Buffered Channels

```go
// Buffered: send doesn't block until buffer is full
ch := make(chan string, 3)

ch <- "one"
ch <- "two"
ch <- "three"
// ch <- "four"  // would block: buffer full

fmt.Println(<-ch)  // one
fmt.Println(<-ch)  // two
fmt.Println(<-ch)  // three
```

Use a buffered channel when the producer can run ahead of the consumer by a known amount, or to decouple producer and consumer timing.

---

# sync.WaitGroup — Wait for Goroutines

```go
var wg sync.WaitGroup

urls := []string{"url1", "url2", "url3"}
results := make([]string, len(urls))

for i, url := range urls {
    wg.Add(1)
    go func(i int, url string) {
        defer wg.Done()
        results[i] = fetch(url)
    }(i, url)
}

wg.Wait()  // blocks until all goroutines call Done()
fmt.Println(results)
```

`wg.Add(1)` before the goroutine starts. `wg.Done()` (via defer) when it finishes. `wg.Wait()` blocks until count reaches zero.

---

# Fan-Out with a Result Channel

```go
func checkURL(url string, ch chan<- string) {
    resp, err := http.Get(url)
    if err != nil {
        ch <- fmt.Sprintf("ERROR %s: %v", url, err)
        return
    }
    resp.Body.Close()
    ch <- fmt.Sprintf("%d %s", resp.StatusCode, url)
}

results := make(chan string, len(urls))
for _, url := range urls {
    go checkURL(url, results)
}
for range urls {
    fmt.Println(<-results)
}
```

`chan<- string` — send-only channel. `<-chan string` — receive-only channel. These are directional type constraints.

---

# select — Wait on Multiple Channels

```go
ch1 := make(chan string, 1)
ch2 := make(chan string, 1)

go func() { ch1 <- "one" }()
go func() { ch2 <- "two" }()

select {
case msg := <-ch1:
    fmt.Println("received from ch1:", msg)
case msg := <-ch2:
    fmt.Println("received from ch2:", msg)
}
```

`select` blocks until one of its cases can proceed, then executes that case. If multiple cases are ready, one is chosen at random.

**Timeout pattern:**
```go
select {
case result := <-ch:
    fmt.Println(result)
case <-time.After(2 * time.Second):
    fmt.Println("timeout!")
}
```

---

# Closing Channels

```go
ch := make(chan int, 5)

go func() {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch)  // signals: no more values coming
}()

for v := range ch {
    fmt.Println(v)  // 0 1 2 3 4
}
// Loop exits when channel is closed and drained
```

Only the **sender** should close a channel. Receiving from a closed channel returns the zero value immediately.

---

# Don't Communicate by Sharing Memory

Go's concurrency philosophy:

> "Do not communicate by sharing memory; instead, share memory by communicating."

- **Threads + mutexes** — share data, protect with locks → race conditions, deadlocks
- **Goroutines + channels** — pass data through channels → ownership is explicit

```go
// sync.Mutex is available when you genuinely need shared state
var mu sync.Mutex
var counter int

mu.Lock()
counter++
mu.Unlock()
```

---

# Key Takeaways

- Goroutines are cheap (~2 KB stack) — use thousands of them
- `go fn()` — launch a goroutine; returns immediately
- `make(chan T)` — unbuffered: send blocks until receive; `make(chan T, n)` — buffered
- `sync.WaitGroup` — count goroutines; wait for all to finish
- `chan<- T` send-only, `<-chan T` receive-only — express intent in function signatures
- `select` — non-blocking choice across multiple channels; add `time.After` for timeouts
- `close(ch)` — sender signals done; `for v := range ch` drains the channel

---

# What's Next — Episode 7

**Real-World Go: Modules, Testing & Building**

- `go.mod` and `go.sum` — dependency management
- `go get` / `go mod tidy` — adding and cleaning up dependencies
- Table-driven tests with the `testing` package
- `go test ./...` — run all tests
- `go build` cross-compilation and release builds
- `golangci-lint` — the standard Go linter

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
