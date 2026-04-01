package foliopdf

import "context"

// Try converts HTML to a watermarked PDF using the public trial endpoint.
// No API key is required; the Authorization header is not sent.
func (c *Client) Try(ctx context.Context, html string, opts *RenderOptions) ([]byte, error) {
	if html == "" {
		return nil, errEmptyHTML
	}
	return c.postForPDFNoAuth(ctx, "/try", buildHTMLRequest(html, opts, false))
}

// TryMarkdown converts Markdown to a watermarked PDF using the public trial endpoint.
// No API key is required; the Authorization header is not sent.
func (c *Client) TryMarkdown(ctx context.Context, markdown string, opts *MarkdownOptions) ([]byte, error) {
	if markdown == "" {
		return nil, errEmptyMarkdown
	}
	return c.postForPDFNoAuth(ctx, "/try/markdown", buildMarkdownRequest(markdown, opts, false))
}

// TryExtract extracts text and metadata from a PDF using the public trial endpoint.
// No API key is required; the Authorization header is not sent.
// The data parameter is raw PDF bytes (max 2MB), which will be base64-encoded before sending.
func (c *Client) TryExtract(ctx context.Context, data []byte) (*ExtractResult, error) {
	if len(data) == 0 {
		return nil, errNilData
	}
	return c.postForExtract(ctx, "/try/extract", buildExtractRequest(data), false)
}
