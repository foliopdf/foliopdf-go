package foliopdf

import "context"

// Manipulate performs a PDF manipulation operation (merge, split, rotate).
// Each entry in inputs is raw PDF bytes, which will be base64-encoded before sending.
func (c *Client) Manipulate(ctx context.Context, operation string, inputs [][]byte, opts *ManipulateOptions) ([]byte, error) {
	if operation == "" {
		return nil, errEmptyOperation
	}
	if len(inputs) == 0 {
		return nil, errEmptyInputs
	}
	return c.postForPDF(ctx, "/manipulate", buildManipulateRequest(operation, inputs, opts, false))
}
