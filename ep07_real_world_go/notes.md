# Episode 7 — Real-World Go: Modules, Testing & Building

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Episodes 1–6

---

## Episode Overview

In this final episode we pull everything together and learn the practices that make Go code production-ready: dependency management with modules, writing and running tests, benchmarking, building distributable binaries, and linting. By the end you'll have a tested, versioned, buildable library.

---

## Section 1: Go Modules In Depth

### go.mod

Every Go module has a `go.mod` file at its root:

```
module github.com/yourname/greet

go 1.22

require (
    github.com/fatih/color v1.16.0
)
```

**Fields:**
- `module` — the module path. Used as the import prefix for all packages in this module
- `go` — minimum Go version required to build this module
- `require` — direct dependencies with pinned versions

### Initializing a module

```bash
mkdir greet
cd greet
go mod init github.com/yourname/greet
```

### Adding a dependency

```bash
go get github.com/fatih/color@latest
```

This:
1. Finds the latest version of `github.com/fatih/color`
2. Adds it to `go.mod`
3. Downloads it to the module cache (`$GOPATH/pkg/mod`)
4. Updates `go.sum` with the hash

### go mod tidy

```bash
go mod tidy
```

`go mod tidy` removes unused dependencies from `go.mod` and `go.sum`, and adds any missing dependencies that your code imports but doesn't declare. Run this before committing.

### go.sum — the lockfile

```
github.com/fatih/color v1.16.0 h1:zmkK9Ngbjj6K5...
github.com/fatih/color v1.16.0/go.mod h1:fL2Uol...
```

`go.sum` stores the expected SHA-256 hash of each module zip and `go.mod` file. When you or CI downloads a module, Go verifies the hash matches. Commit `go.sum` alongside `go.mod`.

### Vendoring (optional)

```bash
go mod vendor
```

Creates a `vendor/` directory with all dependencies copied in. Useful for:
- Building without network access
- Code audits
- CI environments with strict egress controls

Build with: `go build -mod=vendor ./...`

### Module proxy and checksum database

By default, Go downloads modules through `proxy.golang.org` (a caching proxy operated by Google) and verifies hashes against `sum.golang.org`. This provides:
- Reliability: modules are cached even if deleted from their origin
- Security: hash verification prevents tampering

---

## Section 2: Testing

### File naming

Tests live in `_test.go` files alongside the code they test:

```
greet/
├── greet.go
└── greet_test.go
```

Test functions must start with `Test` and accept `*testing.T`:

```go
func TestHello(t *testing.T) {
    // ...
}
```

### Package naming conventions

```go
// Same-package tests — access unexported identifiers
package greet

// Black-box tests — only access exported identifiers (recommended for library packages)
package greet_test
```

### The greet package

```go
// greet.go
package greet

import "fmt"

// Hello returns a greeting for the given name.
// If name is empty, it greets the world.
func Hello(name string) string {
    if name == "" {
        return "Hello, World!"
    }
    return fmt.Sprintf("Hello, %s!", name)
}
```

### Basic test

```go
// greet_test.go
package greet_test

import (
    "testing"
    "github.com/yourname/greet"
)

func TestHelloBasic(t *testing.T) {
    got := greet.Hello("Alice")
    want := "Hello, Alice!"
    if got != want {
        t.Errorf("Hello(%q) = %q; want %q", "Alice", got, want)
    }
}
```

### t.Fatal vs t.Error

```go
// t.Error — marks the test failed, continues execution
t.Errorf("got %q; want %q", got, want)

// t.Fatal — marks the test failed, stops this test function immediately
t.Fatalf("setup failed: %v", err)

// t.Log — prints only if test fails or -v flag is used
t.Logf("intermediate value: %v", v)
```

---

## Section 3: Table-Driven Tests

Table-driven tests are the idiomatic Go pattern. One test function, many cases:

```go
func TestHello(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        {
            name:  "with name",
            input: "Alice",
            want:  "Hello, Alice!",
        },
        {
            name:  "empty name",
            input: "",
            want:  "Hello, World!",
        },
        {
            name:  "unicode name",
            input: "世界",
            want:  "Hello, 世界!",
        },
        {
            name:  "emoji",
            input: "🤖",
            want:  "Hello, 🤖!",
        },
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got := greet.Hello(tc.input)
            if got != tc.want {
                t.Errorf("Hello(%q) = %q; want %q", tc.input, got, tc.want)
            }
        })
    }
}
```

**Why table-driven tests:**
- Adding a new case is one line
- Sub-tests (`t.Run`) give each case a name in the output
- Failures are isolated: one failing case doesn't prevent others from running
- The pattern scales to complex inputs and multiple assertions

### Running sub-tests

```bash
# Run all sub-tests
go test -run TestHello ./...

# Run a specific sub-test
go test -run "TestHello/empty_name" ./...
# Note: spaces in sub-test names become underscores in the filter
```

---

## Section 4: Test Helpers and testify

### Test helpers

```go
func assertEqual(t *testing.T, got, want string) {
    t.Helper()  // marks this as a helper — error line points to caller
    if got != want {
        t.Errorf("got %q; want %q", got, want)
    }
}
```

`t.Helper()` causes the test framework to report the calling line, not the helper's line, when an assertion fails.

### testify (optional third-party)

```bash
go get github.com/stretchr/testify@latest
```

```go
import "github.com/stretchr/testify/assert"

func TestHello(t *testing.T) {
    assert.Equal(t, "Hello, Alice!", greet.Hello("Alice"))
    assert.Equal(t, "Hello, World!", greet.Hello(""))
}
```

`testify/assert` provides readable error messages and many assertion helpers. It is widely used but not required — the standard library is sufficient for most projects.

---

## Section 5: Benchmarks

Benchmarks live in `_test.go` files and start with `Benchmark`:

```go
func BenchmarkHello(b *testing.B) {
    for i := 0; i < b.N; i++ {
        greet.Hello("Alice")
    }
}
```

`b.N` is determined by the framework. It runs the loop until it has enough samples for a stable measurement.

### Running benchmarks

```bash
# Run benchmarks in the current package
go test -bench=. ./...

# Run benchmarks matching a pattern
go test -bench=BenchmarkHello ./...

# Include memory allocation stats
go test -bench=. -benchmem ./...
```

Sample output:
```
BenchmarkHello-8    28567890    41.8 ns/op    24 B/op    1 allocs/op
```

- `28567890` — number of iterations
- `41.8 ns/op` — nanoseconds per operation
- `24 B/op` — bytes allocated per operation
- `1 allocs/op` — heap allocations per operation

### Setup and timer control

```go
func BenchmarkHelloWithSetup(b *testing.B) {
    name := strings.Repeat("A", 100)  // setup — not measured
    b.ResetTimer()                     // exclude setup from timing
    for i := 0; i < b.N; i++ {
        greet.Hello(name)
    }
}
```

---

## Section 6: go test Flags

```bash
# Run all tests, verbose
go test -v ./...

# Race detector — detects data races at runtime
go test -race ./...

# Coverage
go test -cover ./...

# Generate coverage profile
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out     # open in browser
go tool cover -func=cover.out     # print per-function coverage

# Timeout (default: 10 minutes)
go test -timeout 30s ./...

# Run tests in parallel (t.Parallel() must be called in each test)
go test -parallel 4 ./...
```

### t.Parallel()

```go
func TestHello(t *testing.T) {
    t.Parallel()  // this test can run concurrently with other parallel tests
    // ...
}
```

---

## Section 7: go build

### Basic build

```bash
# Build the package in the current directory
go build .

# Build a specific main package
go build -o greet ./cmd/greet

# Install to $GOPATH/bin
go install ./cmd/greet
```

### Cross-compilation

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o greet-linux-amd64 ./cmd/greet

# Linux ARM64 (e.g., AWS Graviton, Raspberry Pi 4)
GOOS=linux GOARCH=arm64 go build -o greet-linux-arm64 ./cmd/greet

# macOS ARM64 (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o greet-darwin-arm64 ./cmd/greet

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -o greet.exe ./cmd/greet
```

No CGO, no external toolchain. Go compiles to any target from any platform.

### Embedding version info with ldflags

```go
// cmd/greet/main.go
package main

import "fmt"

var (
    version = "dev"
    commit  = "none"
    date    = "unknown"
)

func main() {
    fmt.Printf("greet %s (%s) built %s\n", version, commit, date)
}
```

```bash
go build \
  -ldflags "-X main.version=1.2.0 \
             -X main.commit=$(git rev-parse --short HEAD) \
             -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o greet ./cmd/greet
```

```
./greet
# greet 1.2.0 (a3b4c5d) built 2024-01-15T10:30:00Z
```

### Stripping debug info for smaller binaries

```bash
go build -ldflags "-s -w" -o greet ./cmd/greet
# -s: strip symbol table
# -w: strip DWARF debug info
# Reduces binary size by ~30%
```

---

## Section 8: golangci-lint

`golangci-lint` is the standard Go linting tool. It runs dozens of linters in parallel.

```bash
# Install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run
golangci-lint run ./...

# Run specific linters
golangci-lint run --enable=errcheck,govet ./...

# Auto-fix what can be fixed
golangci-lint run --fix ./...
```

### .golangci.yml

```yaml
linters:
  enable:
    - errcheck      # check that error returns are handled
    - govet         # go vet
    - staticcheck   # advanced static analysis
    - gofmt         # formatting
    - goimports     # import grouping
    - revive        # opinionated style
    - gosec         # security issues
    - exhaustive    # exhaustive enum switches

linters-settings:
  errcheck:
    check-blank: true

issues:
  exclude-rules:
    - path: _test\.go
      linters: [errcheck]
```

---

## Section 9: Standard Project Layout

```
myproject/
├── go.mod
├── go.sum
├── README.md
├── .golangci.yml
├── Makefile
├── cmd/
│   └── myproject/
│       └── main.go          ← main package, thin entry point
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go
│   └── server/
│       ├── server.go
│       └── server_test.go
└── pkg/
    └── greet/
        ├── greet.go
        └── greet_test.go
```

**Makefile example:**
```makefile
.PHONY: build test lint clean

build:
	go build -o bin/myproject ./cmd/myproject

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/
```

---

## Key Takeaways

- `go.mod` declares the module and dependencies; `go.sum` locks hashes — commit both
- `go get pkg@version` adds a dependency; `go mod tidy` cleans up
- Tests are in `_test.go` files; `func TestXxx(t *testing.T)`; run with `go test ./...`
- Table-driven tests: `for _, tc := range tests { t.Run(tc.name, ...) }`
- `go test -race` — required for concurrent code; `-cover` — measure coverage
- `GOOS=linux GOARCH=amd64 go build` — cross-compile from any platform
- `-ldflags "-X main.version=1.0.0"` — embed version info at build time
- `golangci-lint run ./...` — run all standard linters

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `go: module X not found` | Dependency not in go.mod | `go get X` or `go mod tidy` |
| `no test files` | Wrong file naming | Files must end in `_test.go` |
| `undefined: greet.hello` | Unexported function in black-box test | Capitalize: `Hello` |
| `race condition detected` | Data race in test | Fix the race; don't disable the detector |

---

## Further Reading

- go.dev/ref/mod — Go module reference
- go.dev/doc/code — "How to Write Go Code" — project structure
- go.dev/blog/subtests — "Using Subtests and Sub-benchmarks"
- pkg.go.dev/testing — testing package documentation
- github.com/golangci/golangci-lint — golangci-lint
