package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// writeFile creates (or overwrites) a file and writes content to it
func writeFile(filename string, content string) error {
	// os.Create creates or truncates the file; returns a *os.File
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("could not create file: %w", err)
	}
	defer file.Close() // always close the file when done

	// Write the content string as bytes
	_, err = file.WriteString(content)
	if err != nil {
		return fmt.Errorf("could not write to file: %w", err)
	}
	return nil
}

// readFile opens a file and reads it line by line using a bufio.Scanner
func readFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {          // Scan() reads one line at a time
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err() // scanner.Err() captures any scan error
}

// appendToFile opens a file in append mode and adds a new line
func appendToFile(filename string, line string) error {
	// os.OpenFile with O_APPEND|O_WRONLY opens for appending
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("could not open file for appending: %w", err)
	}
	defer file.Close()

	_, err = file.WriteString(line + "\n")
	return err
}

func main() {
	filename := "journal.txt"
	timestamp := time.Now().Format("2006-01-02 15:04:05") // Go's reference time layout

	fmt.Println("=== Go File I/O Demo ===\n")

	// --- STEP 1: Write a new file ---
	fmt.Println("📝 Step 1: Writing to file...")
	initialContent := fmt.Sprintf("Go File I/O Journal\nCreated: %s\n\n", timestamp)
	if err := writeFile(filename, initialContent); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Printf("   ✅ File '%s' created.\n\n", filename)

	// --- STEP 2: Append entries ---
	fmt.Println("➕ Step 2: Appending entries...")
	entries := []string{
		"Entry 1: Go uses os.Create() to make new files.",
		"Entry 2: bufio.Scanner reads files efficiently line by line.",
		"Entry 3: O_APPEND flag adds content without overwriting.",
	}
	for _, entry := range entries {
		if err := appendToFile(filename, entry); err != nil {
			fmt.Fprintln(os.Stderr, "Append error:", err)
			os.Exit(1)
		}
		fmt.Println("   Added:", entry)
	}
	fmt.Println()

	// --- STEP 3: Read and display the file ---
	fmt.Println("📖 Step 3: Reading file contents...")
	lines, err := readFile(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Read error:", err)
		os.Exit(1)
	}
	fmt.Println(strings.Repeat("-", 50))
	for i, line := range lines {
		fmt.Printf("  Line %02d: %s\n", i+1, line)
	}
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("\n   Total lines read: %d\n\n", len(lines))

	// --- STEP 4: Get file metadata ---
	fmt.Println("📊 Step 4: File metadata...")
	info, err := os.Stat(filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Stat error:", err)
		os.Exit(1)
	}
	fmt.Printf("   Name     : %s\n", info.Name())
	fmt.Printf("   Size     : %d bytes\n", info.Size())
	fmt.Printf("   Modified : %s\n", info.ModTime().Format("2006-01-02 15:04:05"))
	fmt.Printf("   Mode     : %s\n\n", info.Mode())

	// --- STEP 5: Delete the file ---
	fmt.Println("🗑️  Step 5: Cleaning up (deleting file)...")
	if err := os.Remove(filename); err != nil {
		fmt.Fprintln(os.Stderr, "Remove error:", err)
		os.Exit(1)
	}
	fmt.Printf("   ✅ File '%s' deleted.\n\n", filename)

	fmt.Println("🎉 All File I/O operations completed successfully!")
}
