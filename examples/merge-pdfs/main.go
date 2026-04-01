package main

import (
	"context"
	"fmt"
	"os"

	foliopdf "github.com/foliopdf/foliopdf-go"
)

func main() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))

	// Read two PDF files from disk.
	pdf1, err := os.ReadFile("document1.pdf")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading document1.pdf: %v\n", err)
		os.Exit(1)
	}

	pdf2, err := os.ReadFile("document2.pdf")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading document2.pdf: %v\n", err)
		os.Exit(1)
	}

	merged, err := client.Manipulate(context.Background(), "merge", [][]byte{pdf1, pdf2}, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile("merged.pdf", merged, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Written merged.pdf (%d bytes)\n", len(merged))
}
