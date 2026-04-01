// Package foliopdf provides a Go client for the FolioPDF API.
//
// The client has zero external dependencies; it uses only net/http and encoding/json
// from the standard library.
//
// Usage:
//
//	client := foliopdf.NewClient("sk_live_...")
//	defer client.Close()
//	pdf, err := client.Render(ctx, "<h1>Hello</h1>", nil)
package foliopdf

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// Version is the SDK version included in the User-Agent header.
	Version = "0.1.0"

	defaultBaseURL = "https://api.foliopdf.dev/v1"
	defaultTimeout = 60 * time.Second
	retryDelay     = 1 * time.Second
)

// Client is the FolioPDF API client. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	http       *http.Client
	ownsClient bool // true if we created the http.Client (and should close it)
}

// Option configures the client.
type Option func(*Client)

// WithBaseURL overrides the default API base URL.
func WithBaseURL(u string) Option {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(u, "/")
	}
}

// WithHTTPClient overrides the default HTTP client.
// When a custom client is provided, Close is a no-op (the caller owns it).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.http = hc
		c.ownsClient = false
	}
}

// NewClient creates a new FolioPDF client.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http: &http.Client{
			Timeout: defaultTimeout,
		},
		ownsClient: true,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Close releases resources held by the client's HTTP transport.
// If a custom HTTP client was provided via WithHTTPClient, Close is a no-op.
func (c *Client) Close() {
	if c.ownsClient {
		c.http.CloseIdleConnections()
	}
}

// --- input validation ---

var (
	errEmptyHTML       = errors.New("foliopdf: html must not be empty")
	errEmptyMarkdown   = errors.New("foliopdf: markdown must not be empty")
	errEmptyTemplateID = errors.New("foliopdf: template_id must not be empty")
	errEmptyOperation  = errors.New("foliopdf: operation must not be empty")
	errEmptyInputs     = errors.New("foliopdf: inputs must not be empty")
	errNilData         = errors.New("foliopdf: data must not be nil")
	errEmptyToken      = errors.New("foliopdf: download token must not be empty")
)

// --- core HTTP transport ---

// post sends a JSON POST request. auth controls whether the Authorization header is sent.
// It retries once on 5xx after a 1-second delay.
func (c *Client) post(ctx context.Context, path string, body any, auth bool) ([]byte, int, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, 0, fmt.Errorf("foliopdf: failed to marshal request: %w", err)
	}

	data, status, err := c.send(ctx, http.MethodPost, path, payload, auth)
	if err != nil {
		return nil, 0, err
	}

	// Retry once on 5xx.
	if status >= 500 {
		select {
		case <-time.After(retryDelay):
		case <-ctx.Done():
			return nil, 0, ctx.Err()
		}
		data, status, err = c.send(ctx, http.MethodPost, path, payload, auth)
		if err != nil {
			return nil, 0, err
		}
	}

	return data, status, nil
}

// send executes a single HTTP request (no retry).
func (c *Client) send(ctx context.Context, method, path string, payload []byte, auth bool) ([]byte, int, error) {
	u := c.baseURL + path

	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(payload))
	if err != nil {
		return nil, 0, fmt.Errorf("foliopdf: failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if auth {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	req.Header.Set("User-Agent", "foliopdf-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("foliopdf: request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("foliopdf: failed to read response body: %w", err)
	}

	return data, resp.StatusCode, nil
}

// --- response handlers ---

// postForPDF sends an authenticated POST and returns raw PDF bytes or a typed error.
func (c *Client) postForPDF(ctx context.Context, path string, body any) ([]byte, error) {
	return c.postForPDFWithAuth(ctx, path, body, true)
}

// postForPDFNoAuth sends an unauthenticated POST and returns raw PDF bytes or a typed error.
func (c *Client) postForPDFNoAuth(ctx context.Context, path string, body any) ([]byte, error) {
	return c.postForPDFWithAuth(ctx, path, body, false)
}

func (c *Client) postForPDFWithAuth(ctx context.Context, path string, body any, auth bool) ([]byte, error) {
	data, status, err := c.post(ctx, path, body, auth)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(status, data)
	}
	return data, nil
}

// postForStored sends a POST and parses the JSON StoredResult response.
func (c *Client) postForStored(ctx context.Context, path string, body any, auth bool) (*StoredResult, error) {
	data, status, err := c.post(ctx, path, body, auth)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(status, data)
	}
	var raw storedResultRaw
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, &APIError{newError("invalid_response", "failed to parse stored response: "+err.Error(), status, "")}
	}
	expiresAt, err := time.Parse(time.RFC3339, raw.ExpiresAt)
	if err != nil {
		return nil, &APIError{newError("invalid_response", "failed to parse expires_at: "+err.Error(), status, "")}
	}
	return &StoredResult{
		Token:     raw.Token,
		URL:       raw.URL,
		ExpiresAt: expiresAt,
		SizeBytes: raw.SizeBytes,
		Filename:  raw.Filename,
	}, nil
}

// postForExtract sends a POST and parses the JSON ExtractResult response.
func (c *Client) postForExtract(ctx context.Context, path string, body any, auth bool) (*ExtractResult, error) {
	data, status, err := c.post(ctx, path, body, auth)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, parseError(status, data)
	}
	var result ExtractResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, &APIError{newError("invalid_response", "failed to parse extract response: "+err.Error(), status, "")}
	}
	return &result, nil
}

// Download retrieves a stored PDF by its download token.
// The token is the credential — no API key is required.
// Download URLs are single-use with a 3-attempt grace window.
func (c *Client) Download(ctx context.Context, token string) ([]byte, error) {
	if token == "" {
		return nil, errEmptyToken
	}

	// Build download URL: strip the API version path (e.g. /v1) and append /downloads/:token.
	parsed, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("foliopdf: invalid base URL: %w", err)
	}
	parsed.Path = "/downloads/" + token

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("foliopdf: failed to create download request: %w", err)
	}
	req.Header.Set("User-Agent", "foliopdf-go/"+Version)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("foliopdf: download request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("foliopdf: failed to read download response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, parseError(resp.StatusCode, data)
	}
	return data, nil
}

// parseError attempts to decode a JSON error body; falls back to a generic APIError.
func parseError(status int, data []byte) FolioPDFError {
	var resp apiErrorResponse
	if err := json.Unmarshal(data, &resp); err == nil && resp.Error.Code != "" {
		return errorFromResponse(status, resp)
	}
	return &APIError{newError("unknown_error", fmt.Sprintf("unexpected status %d: %s", status, string(data)), status, "")}
}

// --- request builders ---

// buildHTMLRequest creates a renderHTMLRequest with optional store flag.
func buildHTMLRequest(html string, opts *RenderOptions, store bool) renderHTMLRequest {
	req := renderHTMLRequest{HTML: html, Store: store}
	if opts != nil {
		req.Options = *opts
	}
	return req
}

// buildMarkdownRequest creates a renderMarkdownRequest with optional store flag.
func buildMarkdownRequest(markdown string, opts *MarkdownOptions, store bool) renderMarkdownRequest {
	req := renderMarkdownRequest{Markdown: markdown, Store: store}
	if opts != nil {
		req.Data = opts.Data
		req.Options = markdownPayload{
			Format:      opts.Format,
			Margin:      opts.Margin,
			HeaderHTML:  opts.HeaderHTML,
			FooterHTML:  opts.FooterHTML,
			Tailwind:    opts.Tailwind,
			Theme:       opts.Theme,
			SyntaxTheme: opts.SyntaxTheme,
		}
	}
	return req
}

// buildTemplateRequest creates a renderTemplateRequest with optional store flag.
func buildTemplateRequest(templateID string, data map[string]any, opts *RenderOptions, store bool) renderTemplateRequest {
	req := renderTemplateRequest{TemplateID: templateID, Data: data, Store: store}
	if opts != nil {
		req.Options = *opts
	}
	return req
}

// buildManipulateRequest creates a manipulateRequest with optional store flag.
func buildManipulateRequest(operation string, inputs [][]byte, opts *ManipulateOptions, store bool) manipulateRequest {
	encoded := make([]manipulateInput, len(inputs))
	for i, in := range inputs {
		encoded[i] = manipulateInput{Data: base64Encode(in)}
	}
	req := manipulateRequest{Operation: operation, Inputs: encoded, Store: store}
	if opts != nil {
		req.Options = opts.Options
	}
	return req
}

// buildExtractRequest creates an extractRequestBody from raw PDF bytes.
func buildExtractRequest(data []byte) extractRequestBody {
	return extractRequestBody{Data: base64Encode(data)}
}
