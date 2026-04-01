package main

import (
	"context"
	"fmt"
	"os"

	foliopdf "github.com/foliopdf/foliopdf-go"
)

func main() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))

	html := `
<!DOCTYPE html>
<html>
<head><title>Invoice</title></head>
<body>
  <h1>Invoice #1001</h1>
  <p>Amount due: $250.00</p>
</body>
</html>`

	pdf, err := client.Render(context.Background(), html, &foliopdf.RenderOptions{
		Format: "A4",
		Margin: &foliopdf.Margin{
			Top:    "20mm",
			Bottom: "20mm",
			Left:   "15mm",
			Right:  "15mm",
		},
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
