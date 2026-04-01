package foliopdf

import (
	"encoding/base64"
	"time"
)

// RenderOptions configures PDF rendering behavior.
type RenderOptions struct {
	// Format is the page format (e.g. "A4", "Letter"). Defaults to "Letter" server-side.
	Format string `json:"format,omitempty"`

	// Margin sets page margins. Each value is a CSS length (e.g. "1in", "20mm").
	Margin *Margin `json:"margin,omitempty"`

	// HeaderHTML is raw HTML injected into the page header.
	HeaderHTML string `json:"header_html,omitempty"`

	// FooterHTML is raw HTML injected into the page footer.
	FooterHTML string `json:"footer_html,omitempty"`

	// Tailwind enables Tailwind CSS processing on the input HTML.
	Tailwind bool `json:"tailwind,omitempty"`
}

// Margin represents page margins as CSS length strings.
type Margin struct {
	Top    string `json:"top,omitempty"`
	Right  string `json:"right,omitempty"`
	Bottom string `json:"bottom,omitempty"`
	Left   string `json:"left,omitempty"`
}

// MarkdownOptions extends RenderOptions with markdown-specific settings.
type MarkdownOptions struct {
	RenderOptions

	// Data is a map of template variables to resolve in the markdown.
	Data map[string]any `json:"data,omitempty"`

	// Theme is the visual theme for the rendered markdown (e.g. "light", "dark").
	Theme string `json:"theme,omitempty"`

	// SyntaxTheme is the syntax highlighting theme for code blocks (e.g. "monokai").
	SyntaxTheme string `json:"syntax_theme,omitempty"`
}

// ManipulateOptions configures PDF manipulation behavior.
type ManipulateOptions struct {
	// Options is a free-form map of operation-specific options.
	Options map[string]any `json:"options,omitempty"`
}

// StoredResult holds the response when a render is requested with stored mode.
// Instead of raw PDF bytes, the server stores the file and returns a download URL.
type StoredResult struct {
	// Token is the 64-character hex download token.
	Token string

	// URL is the full download URL (e.g. https://api.foliopdf.dev/downloads/:token).
	URL string

	// ExpiresAt is when the download link expires.
	// Trial endpoints: 15 minutes. Authenticated endpoints: 1 hour.
	ExpiresAt time.Time

	// SizeBytes is the size of the stored PDF in bytes.
	SizeBytes int64

	// Filename is the suggested filename for the download.
	Filename string
}

// storedResultRaw is the JSON wire format for StoredResult (ExpiresAt as string).
type storedResultRaw struct {
	Token     string `json:"token"`
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
	SizeBytes int64  `json:"size_bytes"`
	Filename  string `json:"filename"`
}

// ExtractResult holds the result of text/metadata extraction from a PDF.
type ExtractResult struct {
	Pages    []ExtractedPage `json:"pages"`
	Text     string          `json:"text"`
	Metadata ExtractMetadata `json:"metadata"`
}

// ExtractedPage holds text and dimensions for a single PDF page.
type ExtractedPage struct {
	PageNumber int     `json:"page_number"`
	Text       string  `json:"text"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
}

// ExtractMetadata holds document-level metadata from a PDF.
type ExtractMetadata struct {
	PageCount int    `json:"page_count"`
	Title     string `json:"title,omitempty"`
	Author    string `json:"author,omitempty"`
	Subject   string `json:"subject,omitempty"`
	Creator   string `json:"creator,omitempty"`
	Producer  string `json:"producer,omitempty"`
	Version   string `json:"version"`
}

// --- internal request types ---

type renderHTMLRequest struct {
	HTML    string        `json:"html"`
	Options RenderOptions `json:"options"`
	Store   bool          `json:"store,omitempty"`
}

type renderMarkdownRequest struct {
	Markdown string          `json:"markdown"`
	Data     map[string]any  `json:"data,omitempty"`
	Options  markdownPayload `json:"options"`
	Store    bool            `json:"store,omitempty"`
}

type markdownPayload struct {
	Format      string  `json:"format,omitempty"`
	Margin      *Margin `json:"margin,omitempty"`
	HeaderHTML  string  `json:"header_html,omitempty"`
	FooterHTML  string  `json:"footer_html,omitempty"`
	Tailwind    bool    `json:"tailwind,omitempty"`
	Theme       string  `json:"theme,omitempty"`
	SyntaxTheme string  `json:"syntax_theme,omitempty"`
}

type renderTemplateRequest struct {
	TemplateID string         `json:"template_id"`
	Data       map[string]any `json:"data,omitempty"`
	Options    RenderOptions  `json:"options"`
	Store      bool           `json:"store,omitempty"`
}

type manipulateInput struct {
	Data string `json:"data"` // base64
}

type manipulateRequest struct {
	Operation string            `json:"operation"`
	Inputs    []manipulateInput `json:"inputs"`
	Options   map[string]any    `json:"options,omitempty"`
	Store     bool              `json:"store,omitempty"`
}

type extractRequestBody struct {
	Data string `json:"data"` // base64
}

// base64Encode encodes raw bytes to standard base64.
func base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}
