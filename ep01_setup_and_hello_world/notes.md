# Episode 1 — Setup & Hello World

**Series:** Go from Scratch
**Channel:** The Debugger Diary
**Prerequisites:** Basic programming experience in any language

---

## Episode Overview

This is the starting point for the Go from Scratch series. By the end of this episode you will have Go installed, a working Hello World program running from the command line, and an understanding of what makes Go worth learning. We also cover `go run` vs `go build`, formatted output with `fmt.Printf`, and how to accept command-line arguments.

---

## Section 1: Why Go?

Go (also called Golang) is a statically-typed, compiled language created at Google by Robert Griesemer, Rob Pike, and Ken Thompson. It was announced in 2009 and reached version 1.0 in 2012. Go was designed to address pain points that Google engineers experienced with C++, Java, and Python at scale: slow compile times, complex dependency management, and difficult-to-reason-about concurrency.

**What Go does well:**
- Extremely fast compilation — even large projects compile in seconds
- Single statically-linked binary output — no runtime, no JVM, no interpreter to install on the target machine
- Simple, orthogonal language design — 25 keywords, one idiomatic way to do most things
- Built-in concurrency primitives — goroutines and channels are first-class, not bolt-ons
- Excellent standard library — HTTP servers, JSON encoding, crypto, SQL, and more out of the box
- Strong tooling — `go fmt`, `go test`, `go build`, `go mod` are all part of the Go distribution

**What Go is similar to:**
- C — similar in performance characteristics and the idea of a compiled, statically-typed systems language, but with garbage collection and much simpler syntax
- Kotlin — both emphasize pragmatism and have type inference; Go is more minimal
- Python — both favor readability and have a "one obvious way to do it" philosophy, but Go is statically typed and compiled

**Where Go is used:**
- Cloud infrastructure: Docker, Kubernetes, Terraform, Prometheus — all written in Go
- Backend services: high-throughput APIs, microservices
- CLIs: many popular developer tools (GitHub CLI, Hugo, k9s)
- Network tools: proxies, load balancers, DNS servers

---

## Section 2: Install Go

Go 1.22 introduced range-over-integers and improved tooling. Use 1.22 or later.

### Option A — mise (Linux / macOS / WSL) — Recommended

`mise` manages multiple language runtimes (Go, Node, Python, Ruby) the same way `nvm` manages Node versions.

```bash
curl https://mise.run | sh
```

Follow the instructions it prints to add mise to your shell profile, then restart your terminal.

```bash
mise use --global go@latest
go version
# go version go1.22.x linux/amd64
```

### Option B — Homebrew (macOS)

```bash
brew install go
go version
# go version go1.22.x darwin/arm64
```

### Option C — go.dev installer (Windows / any OS)

1. Go to go.dev/dl
2. Download the latest `.msi` (Windows), `.pkg` (macOS), or `.tar.gz` (Linux)
3. Run the installer — it sets up PATH automatically
4. Open a new terminal: `go version`

### Verify the install

```bash
go version
# go version go1.22.x windows/amd64

go env GOPATH
# C:\Users\you\go  (Windows)
# /home/you/go     (Linux/macOS)
```

`GOPATH` is the workspace where Go stores:
- `GOPATH/pkg/mod` — downloaded module cache
- `GOPATH/bin` — installed tool binaries (e.g., `gopls`, `golangci-lint`)

Your project code lives anywhere you like — not inside GOPATH.

---

## Section 3: Go Modules

Every Go project is a **module**. A module is a collection of Go packages with a shared `go.mod` file that declares the module path and Go version.

Create a new module:

```bash
mkdir hello
cd hello
go mod init github.com/yourname/hello
```

`go.mod` is created:

```
module github.com/yourname/hello

go 1.22
```

**Module path conventions:**
- Use a domain you own: `github.com/yourname/hello`, `mycompany.com/tools/deploy`
- The path is just an identifier — Go does not contact GitHub when you run `go mod init`
- For local experiments, any path works: `go mod init hello`

You do not need a virtual environment like Python's `venv`. The module file pins dependency versions and the module cache (`GOPATH/pkg/mod`) is shared across projects — no per-project copy needed.

---

## Section 4: Hello World — Step by Step

### Create the file

Create `hello.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

### Run it

```bash
go run hello.go
# Hello, World!
```

### Breaking it down

**`package main`**
Every Go file starts with a package declaration. The `main` package is special — it tells the Go compiler that this package is an executable program (not a library). Every executable must have exactly one `package main` with exactly one `func main()`.

**`import "fmt"`**
Go requires you to import every package you use. Unused imports are a compile error. `fmt` is the standard library package for formatted I/O — it provides `Println`, `Printf`, `Sprintf`, `Fprintf`, `Errorf`, and more.

**`func main()`**
The entry point. Go always starts execution here. Unlike Python, there is no `if __name__ == "__main__":` guard — Go executable files always have a `main` function. There are no command-line arguments in the signature; use `os.Args` or the `flag` package instead.

**`fmt.Println("Hello, World!")`**
`Println` writes its arguments to stdout separated by spaces, and appends a newline. `fmt.Println("Hello,", "World!")` outputs `Hello, World!`. The capital `P` matters — in Go, exported identifiers (visible outside their package) start with a capital letter.

### Compare to Java and Python

```java
// Java
public class HelloWorld {
    public static void main(String[] args) {
        System.out.println("Hello, World!");
    }
}
```

```python
# Python
print("Hello, World!")
```

```go
// Go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

Go sits between Java and Python: more structured than Python (explicit packages, explicit imports, explicit entry point) but far less ceremonious than Java (no class wrapper, no `static`, no `System.out.`).

---

## Section 5: go run vs go build

### go run

```bash
go run hello.go
# Hello, World!
```

`go run` compiles the file to a temporary directory and immediately executes it. The binary is discarded after the run. Use this during development.

You can also run an entire package:
```bash
go run .
```

### go build

```bash
go build -o hello
./hello
# Hello, World!
```

`go build` produces a self-contained binary. On Linux/macOS, it is statically linked by default (no shared libraries needed). You can copy this binary to any machine with the same OS/architecture and it runs — no Go installation required.

**Cross-compilation:**
```bash
GOOS=linux GOARCH=amd64 go build -o hello-linux
GOOS=windows GOARCH=amd64 go build -o hello.exe
GOOS=darwin GOARCH=arm64 go build -o hello-mac
```

This is one of Go's killer features — compile for any target from any machine.

---

## Section 6: fmt.Printf — Formatted Output

`fmt.Printf` works like C's `printf` — a format string with verb placeholders:

```go
name := "Debugger Diary"
episode := 1
pi := 3.14159265

fmt.Printf("Hello, %s!\n", name)
fmt.Printf("Episode: %d\n", episode)
fmt.Printf("Pi to 2 places: %.2f\n", pi)
fmt.Printf("Type of name: %T\n", name)
fmt.Printf("Any value: %v\n", []int{1, 2, 3})
```

Output:
```
Hello, Debugger Diary!
Episode: 1
Pi to 2 places: 3.14
Type of name: string
Any value: [1 2 3]
```

**Common format verbs:**

| Verb | Meaning |
|------|---------|
| `%s` | String |
| `%d` | Integer (decimal) |
| `%f` | Float (default precision) |
| `%.2f` | Float with 2 decimal places |
| `%v` | Default format for any type |
| `%+v` | Struct with field names |
| `%T` | Type of the value |
| `%p` | Pointer address |
| `%b` | Integer in binary |
| `%x` | Integer in hex |

**Sprintf** — format to a string instead of stdout:
```go
msg := fmt.Sprintf("Hello, %s!", name)
fmt.Println(msg)
```

---

## Section 7: Command-Line Arguments

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintln(os.Stderr, "Usage: hello <name>")
        os.Exit(1)
    }
    name := os.Args[1]
    fmt.Printf("Hello, %s!\n", name)
}
```

```bash
go run hello.go Alice
# Hello, Alice!

go run hello.go
# Usage: hello <name>
# exit status 1
```

`os.Args` is a `[]string` (slice of strings). `os.Args[0]` is always the program name; arguments start at index 1. `fmt.Fprintln(os.Stderr, ...)` writes to stderr — the conventional destination for error messages. `os.Exit(1)` terminates with a non-zero exit code, signaling failure to the calling shell.

For real CLI programs, use the `flag` package (standard library) or third-party packages like `cobra` or `urfave/cli`.

---

## Section 8: gofmt and Code Style

Go has zero style debates. There is one canonical formatter and it ships with the language:

```bash
gofmt -w hello.go
```

`-w` writes the formatted output back to the file in place. Without `-w`, it prints the formatted version to stdout.

**Rules enforced by gofmt:**
- Tabs for indentation (not spaces)
- Opening brace `{` on the same line as the statement
- Specific spacing around operators and after keywords
- Consistent import grouping (stdlib, then third-party)

**VS Code** runs `gofmt` (or `goimports`) on every save when the Go extension is installed. You will never manually format Go code.

**goimports** — like gofmt but also adds/removes import statements:
```bash
go install golang.org/x/tools/cmd/goimports@latest
goimports -w hello.go
```

---

## Section 9: VS Code Workflow

1. Install the **Go** extension (identifier: `golang.Go`) from the VS Code marketplace
2. Open a folder containing `go.mod`: **File → Open Folder**
3. VS Code prompts to install `gopls` (the Go language server) and other tools — click **Install All**
4. Create or open a `.go` file
5. Press **F5** to run with the debugger — VS Code generates a `launch.json` automatically
6. **Ctrl+`** opens the integrated terminal

**Useful shortcuts:**
- **F5** — run with debugger
- **Ctrl+Shift+P** → "Go: Test Function at Cursor" — run a single test
- **Alt+Shift+F** — format file (or auto on save)
- **F12** — go to definition
- **Shift+F12** — find all references

**Recommended extensions:**
- `golang.Go` — the official Go extension; includes gopls, debugger, test runner

---

## Key Takeaways

- Go 1.22+ — install via mise, Homebrew, or go.dev
- `go mod init <module-path>` — every project starts with a module; no virtual environment needed
- `go run <file>.go` — compile and run without producing a binary; great for development
- `go build -o <name>` — produce a self-contained, statically-linked binary
- `package main` + `func main()` — every executable has exactly one of each
- `fmt.Println` / `fmt.Printf` — standard output; `%s` `%d` `%f` `%v` are the common verbs
- `os.Args` — command-line arguments as a `[]string`
- `gofmt` — canonical formatter, run automatically by VS Code on save

---

## Common Errors

| Error | Cause | Fix |
|---|---|---|
| `go: command not found` | Go not on PATH | Restart terminal after install; check PATH |
| `no required module provides package X` | Missing import or dependency | Run `go get X` or `go mod tidy` |
| `imported and not used: "fmt"` | Unused import | Remove the import; Go enforces this |
| `undefined: fmt.println` | Wrong capitalization | It's `fmt.Println` — exported identifiers are capitalized |
| `syntax error: unexpected newline` | Missing brace | Opening `{` must be on the same line |

---

## Further Reading

- go.dev/tour — interactive Go tour in the browser
- go.dev/doc/effective_go — Effective Go: idiomatic patterns
- pkg.go.dev/fmt — fmt package documentation
- Episode 2: Variables, Types & Zero Values — static typing, `:=`, zero values, constants
