package foliopdf

import "context"

// Extract extracts text and metadata from a PDF.
// The data parameter is raw PDF bytes, which will be base64-encoded before sending.
func (c *Client) Extract(ctx context.Context, data []byte) (*ExtractResult, error) {
	if len(data) == 0 {
		return nil, errNilData
	}
	return c.postForExtract(ctx, "/extract", buildExtractRequest(data), true)
}
