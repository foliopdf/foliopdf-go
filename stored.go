package foliopdf

import "context"

// RenderStored converts HTML to PDF and stores it on the server,
// returning a single-use download URL instead of raw bytes.
func (c *Client) RenderStored(ctx context.Context, html string, opts *RenderOptions) (*StoredResult, error) {
	if html == "" {
		return nil, errEmptyHTML
	}
	return c.postForStored(ctx, "/render", buildHTMLRequest(html, opts, true), true)
}

// RenderMarkdownStored converts Markdown to PDF and stores it on the server,
// returning a single-use download URL instead of raw bytes.
func (c *Client) RenderMarkdownStored(ctx context.Context, markdown string, opts *MarkdownOptions) (*StoredResult, error) {
	if markdown == "" {
		return nil, errEmptyMarkdown
	}
	return c.postForStored(ctx, "/render/markdown", buildMarkdownRequest(markdown, opts, true), true)
}

// RenderTemplateStored renders a stored template and stores the result on the server,
// returning a single-use download URL instead of raw bytes.
func (c *Client) RenderTemplateStored(ctx context.Context, templateID string, data map[string]any, opts *RenderOptions) (*StoredResult, error) {
	if templateID == "" {
		return nil, errEmptyTemplateID
	}
	return c.postForStored(ctx, "/render/template", buildTemplateRequest(templateID, data, opts, true), true)
}

// ManipulateStored performs a PDF manipulation and stores the result on the server,
// returning a single-use download URL instead of raw bytes.
func (c *Client) ManipulateStored(ctx context.Context, operation string, inputs [][]byte, opts *ManipulateOptions) (*StoredResult, error) {
	if operation == "" {
		return nil, errEmptyOperation
	}
	if len(inputs) == 0 {
		return nil, errEmptyInputs
	}
	return c.postForStored(ctx, "/manipulate", buildManipulateRequest(operation, inputs, opts, true), true)
}

// TryStored converts HTML to a watermarked PDF using the public trial endpoint
// and stores it on the server, returning a single-use download URL.
// No API key is required.
func (c *Client) TryStored(ctx context.Context, html string, opts *RenderOptions) (*StoredResult, error) {
	if html == "" {
		return nil, errEmptyHTML
	}
	return c.postForStored(ctx, "/try", buildHTMLRequest(html, opts, true), false)
}

// TryMarkdownStored converts Markdown to a watermarked PDF using the public trial endpoint
// and stores it on the server, returning a single-use download URL.
// No API key is required.
func (c *Client) TryMarkdownStored(ctx context.Context, markdown string, opts *MarkdownOptions) (*StoredResult, error) {
	if markdown == "" {
		return nil, errEmptyMarkdown
	}
	return c.postForStored(ctx, "/try/markdown", buildMarkdownRequest(markdown, opts, true), false)
}
