# Getting Started with Go (Golang) – A Beginner's Toolkit
## File I/O on Linux | Moringa School AI-Assisted Learning Assessment

*Generative AI Module | Project Week Submission*

---

## Table of Contents
1. [Title & Objective](#1-title--objective)
2. [Technology Overview](#2-technology-overview)
3. [System Requirements](#3-system-requirements)
4. [Installation & Setup](#4-installation--setup-instructions)
5. [Minimal Working Example](#5-minimal-working-example)
6. [AI Prompt Journal](#6-ai-prompt-journal)
7. [Common Issues & Fixes](#7-common-issues--fixes)
8. [Debugging With AI](#8-debugging-with-ai)
9. [Documentation Guide](#9-documentation-guide)
10. [References](#10-references)

---

## 1. Title & Objective

**Technology:** Go (Golang)

**Why Go?** The Moringa 6-step *Thinking in AI* framework was applied when choosing this project:

1. **Pick a language** — Go: modern, compiled, not Python/Java/JavaScript, in-demand
2. **System design** — CLI program; no frontend needed for File I/O
3. **Environment & tools** — Go toolchain + VS Code with Go extension on Linux
4. **Optimization** — functions are isolated so new file operations can be added without touching existing code
5. **Structure of output** — clear step-by-step terminal output with emoji markers per operation
6. **Test** — each function is independently testable; edge cases documented in Section 7

**End Goal:** Build and run a Go program demonstrating five fundamental file operations on Linux: create, write, append, read line-by-line, retrieve metadata, and delete — using zero external packages.

---

## 2. Technology Overview

**What is Go?**
Go (Golang) is an open-source, statically typed, compiled, garbage-collected language released by Google in 2009. Its standard library is comprehensive enough that this entire demo uses zero third-party packages.

**GenAI Model Context (from Moringa curriculum):**

| Model Type | Examples | Relevance |
|---|---|---|
| Transformers | Claude, Gemini, Sora | Used via ai.moringaschool.com to learn Go |
| Diffusion Models | Midjourney | Image generation — not used here |
| GANs | DeepFaceLab, Faceswap | Not used here |
| Autoregressive Models | GPT-4 | Powers coding assistants |

**Real-World Example:** Kubernetes — which runs containerised workloads at Google, AWS, Azure, and thousands of companies — is written entirely in Go.

---

## 3. System Requirements

| Requirement | Details |
|---|---|
| OS | Linux — any distro (Ubuntu, Arch, Fedora, Debian, Kali, etc.) |
| Architecture | amd64 or arm64 |
| Disk Space | ~500 MB |
| Internet | Required for install only |
| Editor | VS Code + Go extension |
| Go Version | 1.21+ |
| Extra Packages | None — all standard library |

---

## 4. Installation & Setup Instructions

> 💡 **Moringa curriculum:** Always set up your Environment (toolkit + compiler) and Tools (IDE) before writing a single line of code — Step 3 of *Thinking in AI*.

### Step 1 — Download Go
```bash
wget https://go.dev/dl/go1.22.3.linux-amd64.tar.gz
# ARM64 (Raspberry Pi):
wget https://go.dev/dl/go1.22.3.linux-arm64.tar.gz
```

### Step 2 — Install
```bash
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.3.linux-amd64.tar.gz
```

### Step 3 — Add to PATH
```bash
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### Step 4 — Verify
```bash
go version
# → go version go1.22.3 linux/amd64
```

### Step 5 — Create Project
```bash
mkdir go-fileio-demo && cd go-fileio-demo
go mod init go-fileio-demo
```

### Step 6 — VS Code Setup
Open Extensions → search **Go (by Google)** → Install → Install All tools when prompted.

---

## 5. Minimal Working Example

### What It Does

| Step | Operation | Go Function |
|---|---|---|
| 1 | Create & Write — journal.txt with timestamp | `os.Create()` + `file.WriteString()` |
| 2 | Append — 3 entries without erasing header | `os.OpenFile()` with `O_APPEND\|O_WRONLY` |
| 3 | Read — line by line | `bufio.NewScanner()` |
| 4 | Stat — name, size, permissions, modified | `os.Stat()` |
| 5 | Delete — clean up | `os.Remove()` |

### go.mod
```
module go-fileio-demo

go 1.21
```

### main.go — Key Sections

```go
import (
    "bufio"    // buffered I/O — efficient line-by-line scanning
    "fmt"      // formatted printing and error construction
    "os"       // file create, open, delete, metadata
    "strings"  // string utilities
    "time"     // current timestamp
)
```

```go
// Go's unique time format — uses reference moment Mon Jan 2 15:04:05 MST 2006
timestamp := time.Now().Format("2006-01-02 15:04:05")

// Create (or truncate) a file
file, err := os.Create(filename)
defer file.Close()              // always runs when function exits
file.WriteString(content)

// Append without overwriting
file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY, 0644)

// Read line by line
scanner := bufio.NewScanner(file)
for scanner.Scan() {
    lines = append(lines, scanner.Text())
}
return lines, scanner.Err()   // always check for mid-scan errors

// File metadata
info, _ := os.Stat(filename)
info.Size()     // bytes
info.ModTime()  // last modified
info.Mode()     // -rw-r--r--

// Delete
os.Remove(filename)
```

### Run It
```bash
go run main.go
# OR
go build -o go-fileio-demo .
./go-fileio-demo
```

### Expected Output
```
=== Go File I/O Demo ===

📝 Step 1: Writing to file...
   ✅ File 'journal.txt' created.

➕ Step 2: Appending entries...
   Added: Entry 1: Go uses os.Create() to make new files.
   Added: Entry 2: bufio.Scanner reads files efficiently line by line.
   Added: Entry 3: O_APPEND flag adds content without overwriting.

📖 Step 3: Reading file contents...
--------------------------------------------------
  Line 01: Go File I/O Journal
  Line 02: Created: 2026-02-20 10:30:00
  Line 03: 
  Line 04: Entry 1: Go uses os.Create() to make new files.
  Line 05: Entry 2: bufio.Scanner reads files efficiently line by line.
  Line 06: Entry 3: O_APPEND flag adds content without overwriting.
--------------------------------------------------

   Total lines read: 6

📊 Step 4: File metadata...
   Name     : journal.txt
   Size     : 213 bytes
   Modified : 2026-02-20 10:30:00
   Mode     : -rw-r--r--

🗑️  Step 5: Cleaning up (deleting file)...
   ✅ File 'journal.txt' deleted.

🎉 All File I/O operations completed successfully!
```

---

## 6. AI Prompt Journal

> 📌 All prompts used via **ai.moringaschool.com**. The **TRICE framework** (Task, Role, Input, Constraints, Examples) was applied throughout.

**Best practices applied (Moringa curriculum):**
- Used AI as a first impression / summarisation tool — not a final conclusion
- Cross-checked every AI-generated response
- Documented everything — prompts, responses, and reflections
- Always asked clarifying questions and asked *why*
- Always tested output before trusting it

---

### Prompt 1 — Learn Important Things Quickly
> *"List facts, formulas, dates, syntax and any key concepts for Go. Help me memorize this information with effective techniques within 4 days with 5 hours per day to become a junior level developer and build a simple File I/O demo at the end of the 4 days."*

**TRICE:** Task = 4-day Go learning plan | Role = senior Go developer + learning coach | Input = Python background, 5hrs/day | Constraints = 4 days, junior level | Examples = runnable code + terminal commands

**AI Response Summary:** Day-by-day plan: D1 = syntax/types/functions; D2 = error handling/os package; D3 = bufio/file patterns; D4 = build + test the full demo. Suggested spaced repetition with Anki for Go syntax cards.

**Reflection:** *Established the entire learning structure. Asking for memorisation techniques (not just content) was a productivity multiplier — a lesson in prompt specificity.*

---

### Prompt 2 — Storytelling 10x Faster
> *"Turn Go key concepts into an engaging story or narrative that will help me learn and improve memorization of concepts. Use Lord of the Rings as a reference story."*

**AI Response Summary:** `main()` = Frodo (entry point of every journey). `os` package = Gandalf (talks to the OS on your behalf). `defer` = Tom Bombadil (always runs at the end, no matter what happens). `bufio.Scanner` = the Palantír (lets you see one line at a time without loading the whole world).

**Reflection:** *The defer/Tom Bombadil analogy was genuinely memorable. Storytelling prompts are highly recommended for abstract Go concepts like goroutines and channels.*

---

### Prompt 3 — Generating a Cheatsheet
> *"Generate a Go cheatsheet for a beginner and use the latest changes made to Go USING THE OFFICIAL DOCUMENTATION SITE."*

**AI Response Summary:** Compact reference covering `:=` vs `var`, all basic types, function signatures, error handling, struct definition, and the key `os`/`bufio`/`fmt` functions — all referenced against go.dev/doc.

**Reflection:** *Constraining AI to use the official docs is critical — it prevented outdated Go 1.18 patterns from appearing. This is the cross-check principle from the curriculum in action.*

---

### Prompt 4 — Visualization
> *"Guide me through a visualization exercise to learn file handling in Go and imagine myself successfully applying this in a real-world programming scenario — like writing an application log system."*

**AI Response Summary:** Mental walkthrough of a server receiving requests, each triggering `appendToFile()` to log a timestamped entry. Mapped `O_APPEND` to the image of a cashier adding receipts to a folder without touching old ones.

**Reflection:** *The log system framing turned File I/O from a toy exercise into a production skill. This directly shaped the journal.txt narrative in the demo code.*

---

### Prompt 5 — Rapid Learning System
> *"Design a 4-day rapid learning system for Go. Structure theory in the morning, practice in the afternoon and review in the evening. Include focus state triggers and retention measurements."*

**AI Response Summary:** Daily rhythm: 60 min theory + concept map (morning) → 2.5 hrs hands-on coding with Pomodoro breaks (afternoon) → 30 min self-quizzing (evening). Focus triggers: clear desk, phone on DND, 10-min walk before each session.

**Reflection:** *The focus state triggers aligned perfectly with the Moringa advice to integrate your schedule. Pomodoro afternoon blocks are now a permanent part of my learning sessions.*

---

### Prompt 6 — Breakdown Key Concepts
> *"Breakdown the key building blocks of Go into a list of 8 items. Use real-world metaphors to explain each. For each, create a mini challenge to assess my understanding and at the end grade my progress."*

**AI Response Summary:** 8 concepts: Packages = city districts, Functions = vending machines, Structs = blueprint forms, Interfaces = job descriptions, Error handling = return receipt on every delivery, Goroutines = parallel kitchen prep cooks, Channels = order tickets between cooks, `defer` = janitor who cleans up last no matter what.

**Mini challenge produced for error handling:**
```go
func safeOpen(name string) (*os.File, error) {
    f, err := os.Open(name)
    if err != nil {
        return nil, fmt.Errorf("safeOpen: %s not found: %w", name, err)
    }
    return f, nil
}
```

**Reflection:** *AI scored my challenge answers 7/8 — concrete and motivating. The metaphors were memorable enough to influence the comments written in main.go.*

---

### Prompt 7 — Extract Information
> *"Extract core principles from the Go official documentation. Create an action-focused summary with implementation steps. Design a 4-day practice plan for the key concepts. Include a knowledge application score. Generate real-world test scenarios."*

**AI Response Summary:** Five Go principles extracted: explicit error handling, composition over inheritance, simplicity over cleverness, concurrency as first-class, standard library first. Knowledge application score after completing the demo: **82/100**.

**Reflection:** *Most comprehensive single prompt of the project. The real-world test scenarios (log rotation, config file reading, CSV parsing) became the inspiration for the edge cases in Section 7.*

---

## 7. Common Issues & Fixes

| Error | Cause | Fix |
|---|---|---|
| `go: command not found` | PATH not set or not reloaded | `source ~/.bashrc` — verify: `echo $PATH \| grep go` |
| `permission denied` | Writing to directory you don't own | Run from `~/projects/` — check with `ls -la` |
| `imported and not used` | Unused import won't compile | Remove it or add usage. VS Code auto-fixes on save. |
| `declared and not used: x` | Unused variable won't compile | Use it or discard: `_ = x` |
| `remove: no such file` | Write step failed silently | Always check `err` after `os.Create` before proceeding |
| Scanner reads 0 lines | File pointer at EOF after writing | Use fresh `os.Open()` for reading — don't reuse write handle |
| `cannot find module` | `go.mod` missing | Run `go mod init go-fileio-demo` inside project folder |

---

## 8. Debugging With AI

> From Moringa curriculum: using AI to debug means it can *easily suggest fixes*, *identify errors and edge cases*, and *help you understand* — but the output won't always be 100%. Iterate and test.

### The Moringa Go-To Debugging Formula

| Step | Name | What to Do |
|---|---|---|
| Step 1 | **RCA — Root Cause Analysis** | Read the full Go error. `open journal.txt: no such file or directory` tells you exactly what failed. |
| Step 2 | **Role Play** | "Act as a senior Go developer. I got this error: [paste]. What is the most likely root cause?" |
| Step 3 | **Actionable To-Do List** | "Give me a 3-step numbered fix checklist" — not a wall of explanation. |
| Step 4 | **Execution & Resolution** | Try each fix, run `go run main.go` after each, paste new errors back in. Document what worked. |

### Always Share With AI When Debugging
- Business logic — what the function is supposed to do
- Edge cases — e.g., "the file may not exist yet"
- Expected input/output
- Enough context — paste the relevant function, not just the error line
- Error log snippets
- End every prompt with: **"Ask me any clarifying questions before suggesting a fix"**

### Debugging Prompt (TRICE Format)
```
Task: Fix a Go file read error.
Role: Act as a senior Go developer and debugger.
Input: My readFile() returns 0 lines even though the file was just written.
       Here is the function: [paste code]
       Here is the error output: [paste]
Constraints: Standard library only. Don't rewrite the function from scratch.
Examples: Show me the corrected function with inline comments.
```

---

## 9. Documentation Guide

> *"Documentation is a love letter to your future self."* — Moringa School GenAI curriculum

### Documentation Types Produced for This Project
- **README.md** — setup and run instructions (onboarding guide)
- **Inline comments** — explain *why* each function/flag is used
- **This Toolkit Document** — full learning journal and reference
- **AI Prompt Journal** (Section 6) — documents the AI-assisted learning process
- **Common Issues table** (Section 7) — bug report / known issues log

### AI Documentation Prompt Template
```
Context: I built a Go File I/O program for a Moringa School assessment.
Target audience: Beginner Go developers on Linux.
Purpose: Help them run the project and understand each file operation.
Scope: Installation, running, expected output, and common errors only.
Structure: Numbered sections with a code block per step.
Writing style: Friendly, precise, jargon-explained.
Example: Use Go by Example (gobyexample.com) as a style reference.
```

---

## 10. References

### Official Go Documentation
- Download: https://go.dev/dl/
- Interactive Tour: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- `os` package: https://pkg.go.dev/os
- `bufio` package: https://pkg.go.dev/bufio

### Learning Resources
- Go by Example: https://gobyexample.com/reading-files
- DigitalOcean Go File Handling: https://www.digitalocean.com/community/tutorials/how-to-work-with-files-in-go
- HuggingFace: https://huggingface.co
- Gartner AI trends: https://www.gartner.com

### Videos
- Tech With Tim — Go Course: https://www.youtube.com/watch?v=un6ZyFkqFKo
- Traversy Media — Go Crash Course: https://www.youtube.com/watch?v=SqrbIlUwR0U

### AI Tools Used (Moringa Resources)
- ai.moringaschool.com — primary interface
- Claude (Anthropic) — code review and documentation
- Perplexity — cross-checking responses
- Cursor 101, V0, Bolt.new, Gamma.app, Gitbook, Notion, AppFlowy

### Recommended Reading
- *Empire of AI* — Karen Hao (Moringa curriculum read)

### Community
- Go Forum: https://forum.golangbridge.org
- Stack Overflow: https://stackoverflow.com/questions/tagged/go
- r/golang: https://www.reddit.com/r/golang/

---

*Moringa School | AI-Assisted Learning Assessment | Go (Golang) File I/O Toolkit | GenAI Module*
