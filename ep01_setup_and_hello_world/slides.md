---
marp: true
theme: default
paginate: true
backgroundColor: #ffffff
---

# Setup & Hello World
### Episode 1 — Go from Scratch
**The Debugger Diary**

---

# Why Go?

- Created at **Google** in 2007 — designed for large-scale systems
- **Fast to compile, fast to run** — static binary, no runtime to install
- **Simple by design** — 25 keywords, one way to do things
- Fixes complexity problems from C++/Java:
  - **Static typing with inference** — safe and concise
  - **Built-in concurrency** — goroutines and channels, not threads
  - **No classes, no inheritance** — structs and interfaces instead
- Ships as a single binary — no dependencies, no venvs, no package manager chaos

---

# What Go Replaces

```java
// Java — Hello World
public class HelloWorld {
    public static void main(String[] args) {
        System.out.println("Hello, World!");
    }
}
```

```go
// Go — Hello World
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

No class wrapper. No `static`. No `System.out.`. No semicolons. Compiles in milliseconds.

---

# Step 1: Install Go

**mise (Linux / macOS / WSL) — recommended**
```bash
curl https://mise.run | sh
mise use --global go@latest
go version
# go version go1.22.x linux/amd64
```

**Homebrew (macOS)**
```bash
brew install go
```

**Windows** — download the `.msi` from go.dev/dl and run it.
Go is added to PATH automatically.

---

# Verify the Install

```bash
go version
# go version go1.22.x windows/amd64

go env GOPATH
# C:\Users\you\go
```

`GOPATH` is where Go stores downloaded modules and installed tools.
Your code does **not** live in GOPATH — it lives anywhere you like.

---

# Step 2: Create a Module

Every Go project is a **module**. Initialize one:

```bash
mkdir hello
cd hello
go mod init github.com/yourname/hello
```

This creates `go.mod`:

```
module github.com/yourname/hello

go 1.22
```

The module path is a unique identifier. Use your GitHub username or any domain you own.

---

# Your First Go File

Create `hello.go`:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

| Piece | What it does |
|---|---|
| `package main` | Marks this as an executable (not a library) |
| `import "fmt"` | Import the format/print standard library package |
| `func main()` | Entry point — Go always starts here |
| `fmt.Println` | Print to stdout with a newline |

---

# Run vs Build

**Run directly (no binary produced):**
```bash
go run hello.go
# Hello, World!
```

**Build a binary:**
```bash
go build -o hello
./hello
# Hello, World!
```

`go run` is great for development. `go build` produces a self-contained binary you can ship anywhere — no Go installation needed on the target machine.

---

# fmt.Printf — Formatted Output

```go
name := "Debugger Diary"
version := 1

fmt.Printf("Hello, %s!\n", name)
fmt.Printf("Episode: %d\n", version)
fmt.Printf("Pi: %.2f\n", 3.14159)
```

Output:
```
Hello, Debugger Diary!
Episode: 1
Pi: 3.14
```

Common verbs: `%s` string, `%d` integer, `%f` float, `%v` any value, `%T` type, `%+v` struct with field names.

---

# Command-Line Arguments

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: hello <name>")
        os.Exit(1)
    }
    name := os.Args[1]
    fmt.Printf("Hello, %s!\n", name)
}
```

```bash
go run hello.go Alice
# Hello, Alice!
```

`os.Args[0]` is the program name; arguments start at index 1.

---

# gofmt — Automatic Formatting

Go ships with a canonical formatter. There is no style debate:

```bash
gofmt -w hello.go
```

Or in VS Code: format-on-save is enabled by default with the Go extension. Every Go file in the world looks the same.

**The rules:**
- Tabs for indentation (not spaces)
- Opening brace on the same line — always
- `gofmt` enforces this; linters reject unformatted code in CI

---

# The Go Playground

No install needed to try Go:

**play.golang.org** — write and run Go in the browser.

Great for:
- Quickly testing syntax
- Sharing reproducible examples
- Experimenting during this series

---

# VS Code Workflow

1. Install the **Go** extension (identifier: `golang.Go`)
2. Open a folder containing `go.mod`
3. VS Code prompts to install `gopls` (language server) and tools — say yes
4. Press **F5** to run with the debugger
5. **Ctrl+`** opens the integrated terminal

**Useful shortcuts:**
- **F5** — run with debugger
- **Ctrl+Shift+P** → "Go: Test Function at Cursor"
- **Alt+Shift+F** — format file

---

# Key Takeaways

- Go 1.22+ — install via mise, Homebrew, or go.dev
- `go mod init <module-path>` — every project starts with a module
- `go run <file>.go` — compile and run without producing a binary
- `go build -o <name>` — produce a self-contained binary
- `package main` + `func main()` — entry point of every executable
- `fmt.Println` / `fmt.Printf` — standard output
- `gofmt` / VS Code Go extension — formatting is automatic and mandatory

---

# What's Next — Episode 2

**Variables, Types & Zero Values**

- Static typing — the compiler knows every type at compile time
- `var` vs `:=` — two ways to declare variables
- Primitive types — `int`, `string`, `float64`, `bool`
- Zero values — what variables hold before you assign them
- `const` and `iota` — Go's way to define constants and enums
- A first look at pointers

**The Debugger Diary** — Go from Scratch
_"Understand the tools, not just the syntax."_
