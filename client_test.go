package foliopdf

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Render
// ---------------------------------------------------------------------------

func TestRender(t *testing.T) {
	expected := []byte("%PDF-1.4 fake")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, "POST")
		assertPath(t, r, "/render")
		assertAuth(t, r, "Bearer test-key")
		assertUserAgent(t, r)

		var req renderHTMLRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "<h1>Hello</h1>", req.HTML, "html")

		w.Header().Set("Content-Type", "application/pdf")
		w.Write(expected)
	}))
	defer srv.Close()

	client := NewClient("test-key", WithBaseURL(srv.URL))
	defer client.Close()

	pdf, err := client.Render(context.Background(), "<h1>Hello</h1>", nil)
	assertNoError(t, err)
	assertEqual(t, string(expected), string(pdf), "pdf bytes")
}

func TestRenderWithOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req renderHTMLRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "Letter", req.Options.Format, "format")
		if req.Options.Margin == nil || req.Options.Margin.Top != "1in" {
			t.Error("expected margin top '1in'")
		}
		if !req.Options.Tailwind {
			t.Error("expected tailwind true")
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", &RenderOptions{
		Format: "Letter", Margin: &Margin{Top: "1in"}, Tailwind: true,
	})
	assertNoError(t, err)
}

func TestRenderEmptyHTML(t *testing.T) {
	client := NewClient("key")
	_, err := client.Render(context.Background(), "", nil)
	if err == nil || err.Error() != "foliopdf: html must not be empty" {
		t.Fatalf("expected empty html error, got %v", err)
	}
}

func TestRenderNilOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		mustDecode(t, r.Body, &body)
		opts := body["options"].(map[string]any)
		if len(opts) != 0 {
			t.Errorf("expected empty options with nil opts, got %v", opts)
		}
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	assertNoError(t, err)
}

// ---------------------------------------------------------------------------
// RenderMarkdown
// ---------------------------------------------------------------------------

func TestRenderMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render/markdown")
		var req renderMarkdownRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "# Title", req.Markdown, "markdown")
		assertEqual(t, "github", req.Options.Theme, "theme")
		assertEqual(t, "test", fmt.Sprint(req.Data["name"]), "data.name")
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.RenderMarkdown(context.Background(), "# Title", &MarkdownOptions{
		Data: map[string]any{"name": "test"}, Theme: "github",
	})
	assertNoError(t, err)
}

func TestRenderMarkdownAllOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req renderMarkdownRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "# Deep", req.Markdown, "markdown")
		assertEqual(t, "Legal", req.Options.Format, "format")
		assertEqual(t, "2cm", req.Options.Margin.Top, "margin.top")
		assertEqual(t, "1cm", req.Options.Margin.Right, "margin.right")
		assertEqual(t, "2cm", req.Options.Margin.Bottom, "margin.bottom")
		assertEqual(t, "1cm", req.Options.Margin.Left, "margin.left")
		assertEqual(t, "<h>H</h>", req.Options.HeaderHTML, "header_html")
		assertEqual(t, "<f>F</f>", req.Options.FooterHTML, "footer_html")
		if !req.Options.Tailwind {
			t.Error("expected tailwind true")
		}
		assertEqual(t, "dark", req.Options.Theme, "theme")
		assertEqual(t, "monokai", req.Options.SyntaxTheme, "syntax_theme")
		assertEqual(t, "val", fmt.Sprint(req.Data["key"]), "data.key")
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.RenderMarkdown(context.Background(), "# Deep", &MarkdownOptions{
		RenderOptions: RenderOptions{
			Format: "Legal", Margin: &Margin{Top: "2cm", Right: "1cm", Bottom: "2cm", Left: "1cm"},
			HeaderHTML: "<h>H</h>", FooterHTML: "<f>F</f>", Tailwind: true,
		},
		Data: map[string]any{"key": "val"}, Theme: "dark", SyntaxTheme: "monokai",
	})
	assertNoError(t, err)
}

func TestRenderMarkdownEmpty(t *testing.T) {
	client := NewClient("key")
	_, err := client.RenderMarkdown(context.Background(), "", nil)
	if err == nil || !strings.Contains(err.Error(), "markdown must not be empty") {
		t.Fatalf("expected empty markdown error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// RenderTemplate
// ---------------------------------------------------------------------------

func TestRenderTemplate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render/template")
		var req renderTemplateRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "invoice-001", req.TemplateID, "template_id")
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.RenderTemplate(context.Background(), "invoice-001", map[string]any{"total": 100}, nil)
	assertNoError(t, err)
}

func TestRenderTemplateEmpty(t *testing.T) {
	client := NewClient("key")
	_, err := client.RenderTemplate(context.Background(), "", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "template_id must not be empty") {
		t.Fatalf("expected empty template_id error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Manipulate
// ---------------------------------------------------------------------------

func TestManipulate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/manipulate")
		var req manipulateRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "merge", req.Operation, "operation")
		if len(req.Inputs) != 2 {
			t.Fatalf("expected 2 inputs, got %d", len(req.Inputs))
		}
		decoded, _ := base64.StdEncoding.DecodeString(req.Inputs[0].Data)
		assertEqual(t, "pdf1", string(decoded), "decoded input[0]")
		w.Write([]byte("merged"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.Manipulate(context.Background(), "merge", [][]byte{[]byte("pdf1"), []byte("pdf2")}, nil)
	assertNoError(t, err)
	assertEqual(t, "merged", string(result), "result")
}

func TestManipulateEmptyOperation(t *testing.T) {
	client := NewClient("key")
	_, err := client.Manipulate(context.Background(), "", [][]byte{[]byte("x")}, nil)
	if err == nil || !strings.Contains(err.Error(), "operation must not be empty") {
		t.Fatalf("expected empty operation error, got %v", err)
	}
}

func TestManipulateEmptyInputs(t *testing.T) {
	client := NewClient("key")
	_, err := client.Manipulate(context.Background(), "merge", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "inputs must not be empty") {
		t.Fatalf("expected empty inputs error, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// Extract
// ---------------------------------------------------------------------------

func TestExtract(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/extract")
		var req extractRequestBody
		mustDecode(t, r.Body, &req)
		decoded, _ := base64.StdEncoding.DecodeString(req.Data)
		assertEqual(t, "fakepdf", string(decoded), "decoded data")

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ExtractResult{
			Text:  "hello world",
			Pages: []ExtractedPage{{PageNumber: 1, Text: "hello world", Width: 612, Height: 792}},
			Metadata: ExtractMetadata{
				PageCount: 1, Title: "Test", Producer: "folio", Version: "1.7",
			},
		})
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.Extract(context.Background(), []byte("fakepdf"))
	assertNoError(t, err)
	assertEqual(t, "hello world", result.Text, "text")
	assertEqual(t, 1, len(result.Pages), "page count")
	assertEqual(t, "Test", result.Metadata.Title, "title")
}

func TestExtractNilData(t *testing.T) {
	client := NewClient("key")
	_, err := client.Extract(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "data must not be nil") {
		t.Fatalf("expected nil data error, got %v", err)
	}
}

func TestExtractMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not valid json"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Extract(context.Background(), []byte("fakepdf"))
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	assertEqual(t, "invalid_response", apiErr.Code(), "error code")
}

// ---------------------------------------------------------------------------
// Trial endpoints
// ---------------------------------------------------------------------------

func TestTry(t *testing.T) {
	expected := []byte("%PDF-watermarked")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, "POST")
		assertPath(t, r, "/try")
		assertUserAgent(t, r)
		assertNoAuth(t, r)

		var req renderHTMLRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "<h1>Trial</h1>", req.HTML, "html")

		w.Write(expected)
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	pdf, err := client.Try(context.Background(), "<h1>Trial</h1>", nil)
	assertNoError(t, err)
	assertEqual(t, string(expected), string(pdf), "pdf bytes")
}

func TestTryWithOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertNoAuth(t, r)
		var req renderHTMLRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "Letter", req.Options.Format, "format")
		if !req.Options.Tailwind {
			t.Error("expected tailwind true")
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	_, err := client.Try(context.Background(), "<p>test</p>", &RenderOptions{Format: "Letter", Tailwind: true})
	assertNoError(t, err)
}

func TestTryEmptyHTML(t *testing.T) {
	client := NewClient("")
	_, err := client.Try(context.Background(), "", nil)
	if err == nil || !strings.Contains(err.Error(), "html must not be empty") {
		t.Fatalf("expected empty html error, got %v", err)
	}
}

func TestTryMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/try/markdown")
		assertNoAuth(t, r)
		var req renderMarkdownRequest
		mustDecode(t, r.Body, &req)
		assertEqual(t, "# Trial", req.Markdown, "markdown")
		assertEqual(t, "elegant", req.Options.Theme, "theme")
		assertEqual(t, "Acme", fmt.Sprint(req.Data["company"]), "data.company")
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	_, err := client.TryMarkdown(context.Background(), "# Trial", &MarkdownOptions{
		Data: map[string]any{"company": "Acme"}, Theme: "elegant",
	})
	assertNoError(t, err)
}

func TestTryExtract(t *testing.T) {
	pdfData := []byte("%PDF-1.4 sample")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, "POST")
		assertPath(t, r, "/try/extract")
		assertNoAuth(t, r)
		assertUserAgent(t, r)

		var req extractRequestBody
		mustDecode(t, r.Body, &req)
		decoded, _ := base64.StdEncoding.DecodeString(req.Data)
		assertEqual(t, string(pdfData), string(decoded), "decoded data")

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ExtractResult{
			Text:     "Invoice #1234",
			Pages:    []ExtractedPage{{PageNumber: 1, Text: "Invoice #1234", Width: 612, Height: 792}},
			Metadata: ExtractMetadata{PageCount: 1, Title: "Invoice", Version: "1.7"},
		})
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	result, err := client.TryExtract(context.Background(), pdfData)
	assertNoError(t, err)
	assertEqual(t, "Invoice #1234", result.Text, "text")
	assertEqual(t, 1, result.Metadata.PageCount, "page_count")
}

// ---------------------------------------------------------------------------
// Stored mode
// ---------------------------------------------------------------------------

func TestRenderStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render")
		assertAuth(t, r, "Bearer sk-test")

		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		assertEqual(t, "<h1>Hello</h1>", fmt.Sprint(body["html"]), "html")

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"abc123","url":"https://api.foliopdf.dev/downloads/abc123","expires_at":"2026-04-01T22:15:00Z","size_bytes":91234,"filename":"document.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("sk-test", WithBaseURL(srv.URL))
	result, err := client.RenderStored(context.Background(), "<h1>Hello</h1>", &RenderOptions{Format: "A4"})
	assertNoError(t, err)
	assertEqual(t, "abc123", result.Token, "token")
	assertEqual(t, "https://api.foliopdf.dev/downloads/abc123", result.URL, "url")
	assertEqual(t, int64(91234), result.SizeBytes, "size_bytes")
	assertEqual(t, "document.pdf", result.Filename, "filename")

	// ExpiresAt should be a proper time.Time, not a string
	expectedTime := time.Date(2026, 4, 1, 22, 15, 0, 0, time.UTC)
	if !result.ExpiresAt.Equal(expectedTime) {
		t.Errorf("expected ExpiresAt %v, got %v", expectedTime, result.ExpiresAt)
	}
}

func TestStoredModeDoesNotAffectNormalRender(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if _, exists := body["store"]; exists {
			t.Error("normal Render() should not send store field")
		}
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	assertNoError(t, err)
}

func TestRenderMarkdownStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render/markdown")
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"tok1","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.RenderMarkdownStored(context.Background(), "# Test", nil)
	assertNoError(t, err)
	assertEqual(t, "tok1", result.Token, "token")
}

func TestRenderTemplateStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render/template")
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		assertEqual(t, "invoice-v2", fmt.Sprint(body["template_id"]), "template_id")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"tok2","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.RenderTemplateStored(context.Background(), "invoice-v2", map[string]any{"n": "A"}, nil)
	assertNoError(t, err)
	assertEqual(t, "tok2", result.Token, "token")
}

func TestManipulateStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/manipulate")
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"tok3","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.ManipulateStored(context.Background(), "merge", [][]byte{[]byte("a"), []byte("b")}, nil)
	assertNoError(t, err)
	assertEqual(t, "tok3", result.Token, "token")
}

func TestTryStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/try")
		assertNoAuth(t, r)
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"trial-tok","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	result, err := client.TryStored(context.Background(), "<h1>Trial</h1>", nil)
	assertNoError(t, err)
	assertEqual(t, "trial-tok", result.Token, "token")
}

func TestTryMarkdownStored(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/try/markdown")
		assertNoAuth(t, r)
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"trial-md","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("", WithBaseURL(srv.URL))
	result, err := client.TryMarkdownStored(context.Background(), "# Trial", nil)
	assertNoError(t, err)
	assertEqual(t, "trial-md", result.Token, "token")
}

func TestRenderStoredWithFullOptions(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		mustDecode(t, r.Body, &body)
		if body["store"] != true {
			t.Error("expected store=true")
		}
		opts := body["options"].(map[string]any)
		assertEqual(t, "A4", fmt.Sprint(opts["format"]), "format")
		margin := opts["margin"].(map[string]any)
		assertEqual(t, "1in", fmt.Sprint(margin["top"]), "margin.top")
		assertEqual(t, "<div>H</div>", fmt.Sprint(opts["header_html"]), "header_html")
		assertEqual(t, "<div>F</div>", fmt.Sprint(opts["footer_html"]), "footer_html")
		assertEqual(t, "true", fmt.Sprint(opts["tailwind"]), "tailwind")

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"full","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":99,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.RenderStored(context.Background(), "<h1>Test</h1>", &RenderOptions{
		Format: "A4", Margin: &Margin{Top: "1in"},
		HeaderHTML: "<div>H</div>", FooterHTML: "<div>F</div>", Tailwind: true,
	})
	assertNoError(t, err)
	assertEqual(t, "full", result.Token, "token")
}

// ---------------------------------------------------------------------------
// Download
// ---------------------------------------------------------------------------

func TestDownload(t *testing.T) {
	expected := []byte("%PDF-1.4 downloaded content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertMethod(t, r, "GET")
		assertPath(t, r, "/downloads/abc123token")
		assertUserAgent(t, r)
		assertNoAuth(t, r)
		w.Header().Set("Content-Type", "application/pdf")
		w.Write(expected)
	}))
	defer srv.Close()

	client := NewClient("sk-test", WithBaseURL(srv.URL+"/v1"))
	pdf, err := client.Download(context.Background(), "abc123token")
	assertNoError(t, err)
	assertEqual(t, string(expected), string(pdf), "pdf bytes")
}

func TestDownloadEmptyToken(t *testing.T) {
	client := NewClient("key")
	_, err := client.Download(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "token must not be empty") {
		t.Fatalf("expected empty token error, got %v", err)
	}
}

func TestDownloadExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(410)
		json.NewEncoder(w).Encode(apiErrorResponse{
			Error: struct {
				Code    string `json:"code"`
				Message string `json:"message"`
				Docs    string `json:"docs"`
			}{
				Code:    "download_expired",
				Message: "Download link exhausted (max 3 attempts)",
				Docs:    "https://docs.foliopdf.dev/api/errors#download_expired",
			},
		})
	}))
	defer srv.Close()

	client := NewClient("sk-test", WithBaseURL(srv.URL+"/v1"))
	_, err := client.Download(context.Background(), "expired-token")
	if err == nil {
		t.Fatal("expected error")
	}
	dlErr, ok := err.(*DownloadExpiredError)
	if !ok {
		t.Fatalf("expected *DownloadExpiredError, got %T: %v", err, err)
	}
	assertEqual(t, "download_expired", dlErr.Code(), "code")
	assertEqual(t, 410, dlErr.Status(), "status")
}

// ---------------------------------------------------------------------------
// Error handling
// ---------------------------------------------------------------------------

func TestAllErrorTypes(t *testing.T) {
	tests := []struct {
		code     string
		status   int
		wantType string
	}{
		{"invalid_request", 400, "*foliopdf.ValidationError"},
		{"unauthorized", 401, "*foliopdf.AuthenticationError"},
		{"template_not_purchased", 402, "*foliopdf.PaymentRequiredError"},
		{"template_not_found", 404, "*foliopdf.NotFoundError"},
		{"rate_limited", 429, "*foliopdf.RateLimitError"},
		{"quota_exceeded", 429, "*foliopdf.QuotaExceededError"},
		{"daily_limit_exceeded", 429, "*foliopdf.DailyLimitExceededError"},
		{"download_expired", 410, "*foliopdf.DownloadExpiredError"},
		{"render_failed", 500, "*foliopdf.RenderError"},
		{"internal_error", 500, "*foliopdf.APIError"},
		{"some_unknown_code", 503, "*foliopdf.APIError"},
	}

	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				json.NewEncoder(w).Encode(apiErrorResponse{
					Error: struct {
						Code    string `json:"code"`
						Message string `json:"message"`
						Docs    string `json:"docs"`
					}{
						Code:    tt.code,
						Message: "msg " + tt.code,
						Docs:    "https://docs.foliopdf.dev/api/errors#" + tt.code,
					},
				})
			}))
			defer srv.Close()

			client := NewClient("key", WithBaseURL(srv.URL))
			_, err := client.Render(context.Background(), "<p>test</p>", nil)
			if err == nil {
				t.Fatal("expected error")
			}

			fpErr, ok := err.(FolioPDFError)
			if !ok {
				t.Fatalf("expected FolioPDFError, got %T", err)
			}
			assertEqual(t, tt.code, fpErr.Code(), "code")
			assertEqual(t, tt.status, fpErr.Status(), "status")
			assertEqual(t, "msg "+tt.code, fpErr.Message(), "message")
			assertEqual(t, "https://docs.foliopdf.dev/api/errors#"+tt.code, fpErr.Docs(), "docs")

			errStr := fpErr.Error()
			if !strings.Contains(errStr, tt.code) {
				t.Errorf("Error() should contain code: %q", errStr)
			}

			gotType := fmt.Sprintf("%T", err)
			assertEqual(t, tt.wantType, gotType, "type")
		})
	}
}

func TestMalformedJSONError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte("not json"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	assertEqual(t, "unknown_error", apiErr.Code(), "code")
	if !strings.Contains(apiErr.Message(), "not json") {
		t.Errorf("expected raw body in message, got %q", apiErr.Message())
	}
}

func TestEmptyBodyError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(502)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr := err.(*APIError)
	assertEqual(t, 502, apiErr.Status(), "status")
}

// ---------------------------------------------------------------------------
// Retry
// ---------------------------------------------------------------------------

func TestRetryOn5xx(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(500)
			w.Write([]byte(`{"error":{"code":"internal_error","message":"temp"}}`))
			return
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	assertNoError(t, err)
	assertEqual(t, int32(2), attempts.Load(), "attempts")
}

func TestNoRetryOn4xx(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		w.WriteHeader(400)
		w.Write([]byte(`{"error":{"code":"invalid_request","message":"bad"}}`))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(context.Background(), "<p>test</p>", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	assertEqual(t, int32(1), attempts.Load(), "attempts")
}

func TestRetryOnStoredMode(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := attempts.Add(1)
		if n == 1 {
			w.WriteHeader(500)
			w.Write([]byte(`{"error":{"code":"internal_error","message":"temp"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"retry-ok","url":"u","expires_at":"2026-04-01T22:00:00Z","size_bytes":1,"filename":"f.pdf"}`)
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	result, err := client.RenderStored(context.Background(), "<p>test</p>", nil)
	assertNoError(t, err)
	assertEqual(t, int32(2), attempts.Load(), "attempts")
	assertEqual(t, "retry-ok", result.Token, "token")
}

func TestContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"error":{"code":"internal_error","message":"temp"}}`))
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	client := NewClient("key", WithBaseURL(srv.URL))
	_, err := client.Render(ctx, "<p>test</p>", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	// Should be a context error (timeout fires before 1s retry delay)
}

// ---------------------------------------------------------------------------
// Concurrency
// ---------------------------------------------------------------------------

func TestConcurrentRequests(t *testing.T) {
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.Write([]byte("pdf"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		go func() {
			_, err := client.Render(context.Background(), "<p>test</p>", nil)
			errs <- err
		}()
	}
	for i := 0; i < 20; i++ {
		if err := <-errs; err != nil {
			t.Errorf("concurrent request failed: %v", err)
		}
	}
	assertEqual(t, int32(20), count.Load(), "request count")
}

// ---------------------------------------------------------------------------
// Configuration
// ---------------------------------------------------------------------------

func TestUserAgent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertUserAgent(t, r)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL))
	client.Render(context.Background(), "<p>test</p>", nil)
}

func TestWithBaseURLTrailingSlash(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assertPath(t, r, "/render")
		w.Write([]byte("ok"))
	}))
	defer srv.Close()

	client := NewClient("key", WithBaseURL(srv.URL+"/"))
	client.Render(context.Background(), "<p>test</p>", nil)
}

func TestClose(t *testing.T) {
	client := NewClient("key")
	client.Close() // should not panic

	// Custom client — Close is no-op
	custom := NewClient("key", WithHTTPClient(&http.Client{}))
	custom.Close() // should not panic
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func assertMethod(t *testing.T, r *http.Request, expected string) {
	t.Helper()
	if r.Method != expected {
		t.Errorf("expected method %q, got %q", expected, r.Method)
	}
}

func assertPath(t *testing.T, r *http.Request, expected string) {
	t.Helper()
	if r.URL.Path != expected {
		t.Errorf("expected path %q, got %q", expected, r.URL.Path)
	}
}

func assertAuth(t *testing.T, r *http.Request, expected string) {
	t.Helper()
	if got := r.Header.Get("Authorization"); got != expected {
		t.Errorf("expected Authorization %q, got %q", expected, got)
	}
}

func assertNoAuth(t *testing.T, r *http.Request) {
	t.Helper()
	if auth := r.Header.Get("Authorization"); auth != "" {
		t.Errorf("expected no Authorization header, got %q", auth)
	}
}

func assertUserAgent(t *testing.T, r *http.Request) {
	t.Helper()
	if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "foliopdf-go/") {
		t.Errorf("expected User-Agent starting with 'foliopdf-go/', got %q", ua)
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func assertEqual[T comparable](t *testing.T, expected, got T, name string) {
	t.Helper()
	if expected != got {
		t.Errorf("%s: expected %v, got %v", name, expected, got)
	}
}

func mustDecode(t *testing.T, body io.Reader, v any) {
	t.Helper()
	if err := json.NewDecoder(body).Decode(v); err != nil {
		t.Fatalf("failed to decode request body: %v", err)
	}
}
