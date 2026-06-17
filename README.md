# Go from Scratch

A YouTube video series by **The Debugger Diary** that teaches Go from the ground up, targeting developers who already know at least one language and want to learn Go quickly.

You will learn variables and static typing, functions and error handling, structs and interfaces, slices and maps, goroutines and channels, and finish with a practical introduction to writing real-world Go with modules, testing, and building.

---

## Who This Is For

- Python, Java, Kotlin, or JavaScript developers who want to add Go to their toolkit
- Backend engineers curious about Go's performance, simplicity, and concurrency model
- Anyone who wants to understand what makes Go's static typing, zero values, and goroutines special

No prior Go knowledge needed. Basic programming experience in any language is enough to follow from Episode 1.

---

## Episodes

| # | Folder | Title |
|---|--------|-------|
| 1 | [ep01_setup_and_hello_world](ep01_setup_and_hello_world/) | Setup & Hello World |
| 2 | [ep02_variables_types_zero_values](ep02_variables_types_zero_values/) | Variables, Types & Zero Values |
| 3 | [ep03_functions_errors](ep03_functions_errors/) | Functions, Multiple Returns & Errors |
| 4 | [ep04_structs_methods_interfaces](ep04_structs_methods_interfaces/) | Structs, Methods & Interfaces |
| 5 | [ep05_slices_maps_range](ep05_slices_maps_range/) | Slices, Maps & Range |
| 6 | [ep06_goroutines_channels](ep06_goroutines_channels/) | Goroutines & Channels — Concurrency Made Simple |
| 7 | [ep07_real_world_go](ep07_real_world_go/) | Real-World Go: Modules, Testing & Building |

---

## How to Use This Repo

Each episode folder contains:

- **`slides.md`** — Marp Markdown presentation. Open in VS Code with the [Marp for VS Code](https://marketplace.visualstudio.com/items?itemName=marp-team.marp-vscode) extension for a live slide preview. Export to PDF/HTML for screen recording.
- **`notes.md`** — Complete reference document with full explanations, all source code, talking points, and further reading.
- **`code/`** — Runnable Go source files for the episode.

---

## Setup

### Install Go

Download Go 1.22+ from [go.dev/dl](https://go.dev/dl) or use a version manager.

**Via `mise` (Linux/macOS/WSL) — recommended:**
```bash
curl https://mise.run | sh
mise use --global go@latest
go version
# go version go1.22.x linux/amd64
```

**Homebrew (macOS):**
```bash
brew install go
go version
```

**Windows:** Download the `.msi` installer from go.dev/dl and run it. Go is added to PATH automatically.

Verify:
```bash
go version
# go version go1.22.x windows/amd64

go env GOPATH
# /home/user/go  (or C:\Users\user\go on Windows)
```

### Create a Go module

Every Go project lives inside a module. Initialize one with:

```bash
mkdir hello
cd hello
go mod init github.com/yourname/hello
```

This creates `go.mod` — the module manifest. You do not need a virtual environment; modules handle dependency isolation.

### Run a Go file

```bash
go run main.go
# Hello, World!
```

Or build a binary:

```bash
go build -o hello
./hello
# Hello, World!
```

### Marp (for slides)

Install the **Marp for VS Code** extension, or use the CLI:

```bash
npm install -g @marp-team/marp-cli
marp ep01_setup_and_hello_world/slides.md --pdf
```

---

## See Also

- `VIDEO_SERIES_PLAN.md` — full episode breakdown with topics, demos, and duration estimates
