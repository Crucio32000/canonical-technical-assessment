package main

import (
	"flag"
	"fmt"
	"os"
	"shred"
	// Replace "shred_go" with your actual module name from go.mod
)

func main() {
	// Define CLI flags
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s <file_path>\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	// Get the file path from positional arguments
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Error: missing file path")
		flag.Usage()
		os.Exit(1)
	}

	targetPath := args[0]

	// Call your shred function
	result, err := shred.Shred(targetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error shredding file: %v\n", err)
		os.Exit(1)
	}

	switch result.ErrorCode {
	case shred.ShredSuccess:
		fmt.Printf("File '%s' shredded successfully. Size: %d bytes\n", targetPath, result.Size)
	case shred.ShredRemovedOnly:
		fmt.Printf("File '%s' was empty and has been removed. Size: 0 bytes\n", targetPath)
	default:
		fmt.Printf("File '%s' could not be shredded. Error code: %d\n", targetPath, result.ErrorCode)
		os.Exit(1)
	}

	os.Exit(1)
}
