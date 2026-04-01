package main

import (
	"context"
	"fmt"
	"os"

	foliopdf "github.com/foliopdf/foliopdf-go"
)

func main() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))

	data := map[string]any{
		"company":      "Acme Corp",
		"invoice_no":   "INV-2026-0042",
		"date":         "2026-03-31",
		"due_date":     "2026-04-30",
		"customer":     "Jane Smith",
		"total":        1250.00,
		"currency":     "USD",
		"items": []map[string]any{
			{"description": "Web Development", "quantity": 10, "rate": 100, "amount": 1000},
			{"description": "Design Review", "quantity": 5, "rate": 50, "amount": 250},
		},
	}

	pdf, err := client.RenderTemplate(context.Background(), "invoice-professional", data, &foliopdf.RenderOptions{
		Format: "A4",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile("invoice.pdf", pdf, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Written invoice.pdf (%d bytes)\n", len(pdf))
}
