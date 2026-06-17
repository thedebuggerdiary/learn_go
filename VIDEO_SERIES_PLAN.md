# Go from Scratch
**Channel:** The Debugger Diary

## Series Goal

This series teaches Go from the ground up, targeting developers who already know at least one language (Python, Kotlin, Java, JavaScript, or similar) and want to become productive in Go quickly. You will learn the language core — static typing, functions, structs, interfaces, slices, maps, and goroutines — and finish with practical real-world patterns: modules, testing with the standard library, and building distributable binaries. Each episode is standalone; you can watch them in order or jump to the topic you need.

---

## Episode Plan

| # | Title | Key Topics | Demo | Duration Est. |
|---|-------|-----------|------|--------------|
| 1 | Setup & Hello World | Install Go, `go mod init`, `go run` vs `go build`, `package main`, `func main()`, `fmt.Println`, `fmt.Printf` | Hello World CLI program | 12–15 min |
| 2 | Variables, Types & Zero Values | Static typing, `var` vs `:=`, primitive types, zero values, type inference, `const`, `iota`, basic pointers | Typed user profile reader | 15–18 min |
| 3 | Functions, Multiple Returns & Errors | Named functions, multiple return values, the `error` interface, `errors.New`, `fmt.Errorf`, closures, `defer` | Safe file-line counter | 15–18 min |
| 4 | Structs, Methods & Interfaces | `struct`, value vs pointer receivers, interfaces (implicit satisfaction), embedding, type assertions | Shape area calculator | 18–22 min |
| 5 | Slices, Maps & Range | Arrays (brief), slices: `make`/`append`/`len`/`cap`, maps: `make`/`delete`/comma-ok, `range` | Employee dataset query | 15–18 min |
| 6 | Goroutines & Channels — Concurrency Made Simple | Why goroutines, `go` keyword, channels (unbuffered/buffered), `select`, `sync.WaitGroup` | Concurrent URL checker | 18–22 min |
| 7 | Real-World Go | `go.mod`/`go.sum`, table-driven tests, `go test`, `go build` cross-compilation, `golangci-lint`, project layout | Typed, tested, published mini library | 15–18 min |

**Total series:** ~108–131 minutes across 7 episodes

---

## Prerequisites

### Knowledge
- Basic programming experience in any language (Python, Kotlin, Java, JavaScript, C++)
- Understanding of what a function, variable, and struct/class is
- For Episode 6: familiarity with threading or async concepts helps but is not required
- For Episode 7: basic understanding of what a package manager does

### Tools to Install

**Go 1.22+**
- Download from go.dev/dl or via `mise`
- Verify: `go version`

**VS Code (recommended)**
- Install the [Go extension](https://marketplace.visualstudio.com/items?itemName=golang.Go) by the Go team
- Gives you IntelliSense, debugger, `gopls` language server, test runner integration

**Marp** (for slides)
- VS Code extension: "Marp for VS Code"
- Or CLI: `npm install -g @marp-team/marp-cli`

---

## Repository Structure

```
learn_go/
├── VIDEO_SERIES_PLAN.md       ← You are here
├── README.md
├── ep01_setup_and_hello_world/
│   ├── slides.md              ← Marp presentation
│   ├── notes.md               ← Full reference + source code
│   └── code/
│       └── hello.go
├── ep02_variables_types_zero_values/
│   ├── slides.md
│   ├── notes.md
│   └── code/
│       └── types.go
├── ep03_functions_errors/
│   ├── slides.md
│   ├── notes.md
│   └── code/
│       └── functions.go
├── ep04_structs_methods_interfaces/
│   ├── slides.md
│   ├── notes.md
│   └── code/
│       └── shapes.go
├── ep05_slices_maps_range/
│   ├── slides.md
│   ├── notes.md
│   └── code/
│       └── collections.go
├── ep06_goroutines_channels/
│   ├── slides.md
│   ├── notes.md
│   └── code/
│       └── concurrent.go
└── ep07_real_world_go/
    ├── slides.md
    ├── notes.md
    └── code/
        ├── go.mod
        ├── greet.go
        └── greet_test.go
```

---

## How to Use This Repo

- **Slides** (`slides.md`): Open in VS Code with the Marp extension for a live preview. Export to PDF or HTML for recording.
- **Notes** (`notes.md`): Full script/reference. Read before recording. Contains all source code, explanations, and talking points.
- **Code** (`code/`): Runnable Go files for each episode. Run with `go run <file>.go`, or open the folder in VS Code and press **F5** to debug.
