package foliopdf

import "context"

// Render converts HTML to PDF.
func (c *Client) Render(ctx context.Context, html string, opts *RenderOptions) ([]byte, error) {
	if html == "" {
		return nil, errEmptyHTML
	}
	return c.postForPDF(ctx, "/render", buildHTMLRequest(html, opts, false))
}

// RenderMarkdown converts Markdown to PDF.
func (c *Client) RenderMarkdown(ctx context.Context, markdown string, opts *MarkdownOptions) ([]byte, error) {
	if markdown == "" {
		return nil, errEmptyMarkdown
	}
	return c.postForPDF(ctx, "/render/markdown", buildMarkdownRequest(markdown, opts, false))
}

// RenderTemplate renders a stored template with the given data.
func (c *Client) RenderTemplate(ctx context.Context, templateID string, data map[string]any, opts *RenderOptions) ([]byte, error) {
	if templateID == "" {
		return nil, errEmptyTemplateID
	}
	return c.postForPDF(ctx, "/render/template", buildTemplateRequest(templateID, data, opts, false))
}
