package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

const (
	iterations = 100000
	line       = "Hello, this is a line of text being written to a file.\n"
	fileName   = "output.txt"
)

// writeUnbuffered writes directly to the file in a loop.
func writeUnbuffered() {
	f, err := os.Create(fileName)
	if err != nil {
		panic(err)
	}

	byteLine := []byte(line)

	fmt.Println("Starting unbuffered write...")
	start := time.Now()

	for i := 0; i < iterations; i++ {
		// Each call to f.Write() is a system call to the OS.
		_, err := f.Write(byteLine)
		if err != nil {
			panic(err)
		}
	}
	f.Close()
	elapsed := time.Since(start)
	fmt.Printf("Unbuffered write took: %s\n", elapsed)
}

// writeBuffered wraps the file in a bufio.Writer.
func writeBuffered() {
	f, err := os.Create(fileName)
	if err != nil {
		panic(err)
	}

	writer := bufio.NewWriter(f)

	fmt.Println("\nStarting buffered write...")
	start := time.Now()

	for i := 0; i < iterations; i++ {
		// WriteString writes to an in-memory buffer, not directly to the file.
		_, err := writer.WriteString(line)
		if err != nil {
			panic(err)
		}
	}

	// This is the point where the actual file write happens.
	err = writer.Flush()
	if err != nil {
		panic(err)
	}
	f.Close()
	elapsed := time.Since(start)
	fmt.Printf("Buffered write took:   %s\n", elapsed)
}

func main() {
	writeUnbuffered()
	writeBuffered()
}