package foliopdf_test

import (
	"context"
	"fmt"
	"os"

	foliopdf "github.com/foliopdf/foliopdf-go"
)

func ExampleClient_Render() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
	defer client.Close()

	pdf, err := client.Render(context.Background(), "<h1>Invoice</h1>", &foliopdf.RenderOptions{
		Format: "A4",
		Margin: &foliopdf.Margin{Top: "20mm", Bottom: "20mm"},
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	os.WriteFile("invoice.pdf", pdf, 0644)
	fmt.Println("wrote", len(pdf), "bytes")
}

func ExampleClient_RenderMarkdown() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
	defer client.Close()

	pdf, err := client.RenderMarkdown(context.Background(), "# Hello {{name}}", &foliopdf.MarkdownOptions{
		Data:        map[string]any{"name": "World"},
		Theme:       "light",
		SyntaxTheme: "monokai",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	os.WriteFile("hello.pdf", pdf, 0644)
	fmt.Println("wrote", len(pdf), "bytes")
}

func ExampleClient_RenderStored() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
	defer client.Close()

	info, err := client.RenderStored(context.Background(), "<h1>Invoice</h1>", &foliopdf.RenderOptions{
		Format: "A4",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("Download: %s (expires %s)\n", info.URL, info.ExpiresAt)
}

func ExampleClient_Try() {
	// No API key needed for trial endpoints.
	client := foliopdf.NewClient("")
	defer client.Close()

	pdf, err := client.Try(context.Background(), "<h1>Trial</h1>", nil)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	os.WriteFile("trial.pdf", pdf, 0644)
	fmt.Println("wrote", len(pdf), "bytes (watermarked)")
}

func ExampleClient_Extract() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
	defer client.Close()

	pdfBytes, _ := os.ReadFile("invoice.pdf")
	result, err := client.Extract(context.Background(), pdfBytes)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("Pages: %d\nText: %s\n", result.Metadata.PageCount, result.Text[:50])
}

func ExampleClient_Download() {
	client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
	defer client.Close()

	// After calling RenderStored, use the token to download:
	pdf, err := client.Download(context.Background(), "a1b2c3d4e5f6...")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	os.WriteFile("downloaded.pdf", pdf, 0644)
	fmt.Println("downloaded", len(pdf), "bytes")
}
