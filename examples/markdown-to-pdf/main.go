package main

import (
	"context"
	"fmt"
	"os"

	foliopdf "github.com/foliopdf/foliopdf-go"
)

func main() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))

	markdown := `# Project Report

## Summary

This is a **quarterly report** for Q1 2026.

### Key Metrics

| Metric      | Value |
|-------------|-------|
| Revenue     | $1.2M |
| Growth      | 15%   |
| Customers   | 340   |

` + "```go\nfmt.Println(\"Hello, World!\")\n```"

	pdf, err := client.RenderMarkdown(context.Background(), markdown, &foliopdf.MarkdownOptions{
		Theme:       "github",
		SyntaxTheme: "dracula",
		RenderOptions: foliopdf.RenderOptions{
			Format: "A4",
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile("report.pdf", pdf, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Written report.pdf (%d bytes)\n", len(pdf))
}
