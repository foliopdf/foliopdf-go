# foliopdf-go

Official Go SDK for the [FolioPDF](https://foliopdf.dev) API. Generate PDFs from HTML, Markdown, and templates. Merge, split, and extract text from PDFs.

Zero external dependencies. Uses only `net/http` and `encoding/json`.

## Installation

```bash
go get github.com/foliopdf/foliopdf-go
```

Requires Go 1.21 or later.

## Quick Start

```go
package main

import (
    "context"
    "os"

    foliopdf "github.com/foliopdf/foliopdf-go"
)

func main() {
    client := foliopdf.NewClient(os.Getenv("FOLIOPDF_API_KEY"))
    defer client.Close()

    pdf, err := client.Render(context.Background(), "<h1>Hello, World!</h1>", nil)
    if err != nil {
        panic(err)
    }

    os.WriteFile("output.pdf", pdf, 0644)
}
```

## Usage

### HTML to PDF

```go
pdf, err := client.Render(ctx, htmlString, &foliopdf.RenderOptions{
    Format:   "A4",
    Margin:   &foliopdf.Margin{Top: "20mm", Bottom: "20mm"},
    Tailwind: true,
})
```

### Markdown to PDF

```go
pdf, err := client.RenderMarkdown(ctx, "# Hello {{name}}", &foliopdf.MarkdownOptions{
    Theme:       "light",
    SyntaxTheme: "monokai",
    Data:        map[string]any{"name": "World"},
})
```

### Template Rendering

```go
pdf, err := client.RenderTemplate(ctx, "invoice-pro", map[string]any{
    "company": "Acme Corp",
    "total":   1250.00,
}, nil)
```

### Merge PDFs

```go
merged, err := client.Manipulate(ctx, "merge", [][]byte{pdf1, pdf2}, nil)
```

### Extract Text and Metadata

```go
result, err := client.Extract(ctx, pdfBytes)
// result.Text, result.Pages, result.Metadata
// result.Metadata.PageCount, result.Metadata.Title, etc.
```

### Stored Mode (Returns Download URL)

When you need a download URL instead of raw bytes (useful for MCP hosted mode or sharing):

```go
info, err := client.RenderStored(ctx, "<h1>Invoice</h1>", &foliopdf.RenderOptions{
    Format: "A4",
})
// info.URL       — single-use download link
// info.Token     — 64-char hex token
// info.ExpiresAt — time.Time (1 hour for auth, 15 min for trial)
// info.SizeBytes — file size
// info.Filename  — suggested filename

// Download the stored PDF later
pdf, err := client.Download(ctx, info.Token)
```

All render methods have a `*Stored` variant: `RenderStored`, `RenderMarkdownStored`, `RenderTemplateStored`, `ManipulateStored`, `TryStored`, `TryMarkdownStored`.

### Trial Endpoints (No API Key Required)

Public trial endpoints return watermarked PDFs with no authentication:

```go
client := foliopdf.NewClient("") // no API key needed

// Trial HTML render
pdf, err := client.Try(ctx, "<h1>Trial</h1>", nil)

// Trial markdown render
pdf, err := client.TryMarkdown(ctx, "# Trial", &foliopdf.MarkdownOptions{
    Theme: "light",
})

// Trial text extraction
result, err := client.TryExtract(ctx, pdfBytes)

// Trial stored mode
info, err := client.TryStored(ctx, "<h1>Trial</h1>", nil)
```

Rate limits: 5 renders/min, 20 renders/day per IP.

## Configuration

```go
// Custom base URL
client := foliopdf.NewClient(apiKey, foliopdf.WithBaseURL("https://custom.api.dev/v1"))

// Custom HTTP client
client := foliopdf.NewClient(apiKey, foliopdf.WithHTTPClient(&http.Client{
    Timeout: 120 * time.Second,
}))

// Always close when done
defer client.Close()
```

## Error Handling

All API errors implement the `FolioPDFError` interface:

```go
type FolioPDFError interface {
    error
    Code() string
    Message() string
    Status() int
    Docs() string
}
```

Typed errors for specific scenarios:

| Error Type                | Code                    | HTTP Status |
|---------------------------|-------------------------|-------------|
| `ValidationError`         | `invalid_request`       | 400         |
| `AuthenticationError`     | `unauthorized`          | 401         |
| `PaymentRequiredError`    | `template_not_purchased`| 402         |
| `NotFoundError`           | `template_not_found`    | 404         |
| `DownloadExpiredError`    | `download_expired`      | 410         |
| `RateLimitError`          | `rate_limited`          | 429         |
| `QuotaExceededError`      | `quota_exceeded`        | 429         |
| `DailyLimitExceededError` | `daily_limit_exceeded`  | 429         |
| `RenderError`             | `render_failed`         | 500         |
| `APIError`                | varies                  | any         |

```go
pdf, err := client.Render(ctx, html, nil)
if err != nil {
    var rateLimited *foliopdf.RateLimitError
    if errors.As(err, &rateLimited) {
        // Back off and retry
    }

    var expired *foliopdf.DownloadExpiredError
    if errors.As(err, &expired) {
        // Generate a new render
    }
}
```

The SDK also validates inputs locally before making network requests. Empty HTML, empty template IDs, nil PDF data, and empty download tokens return immediate errors.

## Retry Behavior

The client automatically retries once on 5xx errors after a 1-second delay. 4xx errors are never retried. Retry respects context cancellation.

## License

MIT
