---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Real-World Go
### Modules, Testing & Building — Episode 7
**The Debugger Diary**

---

# What We Cover Today

- **Modules** — `go.mod`, `go.sum`, `go get`, `go mod tidy`
- **Testing** — `testing` package, table-driven tests, `go test`
- **Benchmarks** — `testing.B`, `go test -bench`
- **Building** — `go build`, cross-compilation, `ldflags`
- **Linting** — `golangci-lint`
- **Project layout** — the standard Go project structure

---

# go.mod — The Module Manifest

```
module github.com/yourname/greet

go 1.22

require (
    github.com/fatih/color v1.16.0
)
```

Every Go project has a `go.mod` file at its root. It declares:
- **module path** — the import path prefix for all packages in this module
- **go version** — minimum Go version required
- **require** — direct dependencies with pinned versions

---

# Adding Dependencies

```bash
# Add a dependency
go get github.com/fatih/color@latest

# Upgrade a dependency
go get github.com/fatih/color@v1.16.0

# Remove unused dependencies and add missing ones
go mod tidy

# Download all dependencies to local cache
go mod download
```

No `venv`, no `pip install`. Dependencies are stored in the global module cache at `$GOPATH/pkg/mod`. Multiple projects share the same cached version — no duplication.

---

# go.sum — The Lockfile

```
github.com/fatih/color v1.16.0 h1:zmkK9Ngbjj6...
github.com/fatih/color v1.16.0/go.mod h1:fL2Uol...
```

`go.sum` records the expected cryptographic hash of each module version. Commit both `go.mod` and `go.sum` to version control. The Go toolchain verifies downloads against these hashes — supply chain attacks are much harder.

---

# Testing — The testing Package

Go's test runner is built in. No third-party library needed.

```go
// greet.go
package greet

import "fmt"

func Hello(name string) string {
    if name == "" {
        return "Hello, World!"
    }
    return fmt.Sprintf("Hello, %s!", name)
}
```

```go
// greet_test.go
package greet

import "testing"

func TestHello(t *testing.T) {
    got := Hello("Alice")
    want := "Hello, Alice!"
    if got != want {
        t.Errorf("Hello(%q) = %q; want %q", "Alice", got, want)
    }
}
```

---

# Table-Driven Tests

Go's idiomatic test pattern — one test function, many cases:

```go
func TestHello(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        {"with name", "Alice", "Hello, Alice!"},
        {"empty name", "", "Hello, World!"},
        {"emoji", "🤖", "Hello, 🤖!"},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got := Hello(tc.input)
            if got != tc.want {
                t.Errorf("got %q; want %q", got, tc.want)
            }
        })
    }
}
```

---

# Running Tests

```bash
# Run all tests in the current package
go test .

# Run all tests in all packages recursively
go test ./...

# Verbose output
go test -v ./...

# Run a specific test
go test -run TestHello ./...

# Run with the race detector
go test -race ./...

# Run with coverage
go test -cover ./...
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out
```

---

# Benchmarks

```go
func BenchmarkHello(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Hello("Alice")
    }
}
```

```bash
go test -bench=. ./...
# BenchmarkHello-8    28567890    41.8 ns/op
```

`b.N` is set by the framework — it runs the loop enough times to get a stable measurement. Use `b.ResetTimer()` if you have setup code before the loop.

---

# go build — Producing Binaries

```bash
# Build for the current OS/arch
go build -o greet ./cmd/greet

# Cross-compile for Linux
GOOS=linux GOARCH=amd64 go build -o greet-linux ./cmd/greet

# Cross-compile for Windows
GOOS=windows GOARCH=amd64 go build -o greet.exe ./cmd/greet

# Embed version info via ldflags
go build \
  -ldflags "-X main.version=1.0.0 -X main.commit=$(git rev-parse HEAD)" \
  -o greet ./cmd/greet
```

No external toolchain needed. Go cross-compiles to any supported platform from any platform.

---

# golangci-lint

`golangci-lint` runs many linters in parallel. It is the standard Go linting tool.

```bash
# Install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run
golangci-lint run ./...
```

**`.golangci.yml`** — configure which linters to enable:
```yaml
linters:
  enable:
    - errcheck     # check that error returns are used
    - govet        # go vet checks
    - staticcheck  # advanced static analysis
    - gofmt        # formatting
    - goimports    # import grouping
```

---

# Standard Project Layout

```
myproject/
├── go.mod
├── go.sum
├── README.md
├── cmd/
│   └── myproject/
│       └── main.go      ← entry point
├── internal/            ← private packages (not importable externally)
│   └── config/
│       └── config.go
└── pkg/                 ← public library packages
    └── greet/
        ├── greet.go
        └── greet_test.go
```

`cmd/` — executable entry points (one subdirectory per binary)
`internal/` — packages that only this module can import
`pkg/` — packages intended for external use

---

# Key Takeaways

- `go.mod` — module manifest; `go.sum` — hash lockfile; commit both
- `go get pkg@version` — add/upgrade; `go mod tidy` — clean up
- Tests live in `_test.go` files; run with `go test ./...`
- Table-driven tests: one `for` loop with a slice of test cases
- `t.Run(name, func)` — sub-tests; `t.Errorf` — failure with message
- `go test -race` — detect data races; `-cover` — coverage
- `GOOS=linux GOARCH=amd64 go build` — cross-compile for any target
- `golangci-lint run ./...` — comprehensive static analysis

---

# The Series is Complete

You now know:

1. **Setup** — modules, `go run`, `go build`
2. **Types** — static typing, zero values, pointers, constants
3. **Functions** — multiple returns, errors, closures, defer
4. **Structs** — methods, interfaces, embedding
5. **Collections** — slices, maps, range
6. **Concurrency** — goroutines, channels, select, WaitGroup
7. **Real-world** — modules, testing, building, linting

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
