# Go File I/O Demo

A minimal Go program demonstrating core file operations: **create, write, append, read, stat, and delete** — using only Go's standard library.

## Prerequisites

- [Go 1.21+](https://go.dev/dl/) installed
- Linux (any distro), macOS, or Windows

## Install Go on Linux

```bash
# Download Go binary
wget https://go.dev/dl/go1.22.3.linux-amd64.tar.gz

# Remove old version (if any) and extract
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.22.3.linux-amd64.tar.gz

# Add to PATH (add this to ~/.bashrc for persistence)
export PATH=$PATH:/usr/local/go/bin

# Verify
go version
```

## Run the Demo

```bash
# Clone or unzip this project, then:
cd go-fileio-demo

# Option A: run directly (no compile step)
go run main.go

# Option B: build a binary, then run
go build -o go-fileio-demo .
./go-fileio-demo
```

## Expected Output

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

## Project Structure

```
go-fileio-demo/
├── main.go      # Full annotated source code
├── go.mod       # Go module definition
└── README.md    # This file
```

## Key Go Packages Used

| Package | Purpose |
|---|---|
| `os` | Create, open, delete files; get metadata |
| `bufio` | Buffered reading (efficient line-by-line scan) |
| `fmt` | Formatted output and error messages |
| `time` | Timestamps for file entries |
| `strings` | String utilities (repeat for separator line) |
