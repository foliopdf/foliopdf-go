package foliopdf

import "fmt"

// FolioPDFError is the interface implemented by all API errors.
type FolioPDFError interface {
	error
	Code() string
	Message() string
	Status() int
	Docs() string
}

// apiErrorResponse is the JSON shape returned by the API on error.
type apiErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Docs    string `json:"docs"`
	} `json:"error"`
}

// apiError is the concrete error type backing all API errors.
// Use errors.As or a type switch on the specific error types below
// (ValidationError, AuthenticationError, etc.) to match by kind.
type apiError struct {
	code    string
	message string
	status  int
	docs    string
}

func (e *apiError) Error() string   { return fmt.Sprintf("foliopdf: %s: %s", e.code, e.message) }
func (e *apiError) Code() string    { return e.code }
func (e *apiError) Message() string { return e.message }
func (e *apiError) Status() int     { return e.status }
func (e *apiError) Docs() string    { return e.docs }

// Concrete error types. Each embeds apiError so all implement FolioPDFError.
// Separate types allow callers to use errors.As or type switches.

// ValidationError is returned for 400 Bad Request (invalid_request).
type ValidationError struct{ apiError }

// AuthenticationError is returned for 401 Unauthorized.
type AuthenticationError struct{ apiError }

// PaymentRequiredError is returned for 402 Payment Required (template_not_purchased).
type PaymentRequiredError struct{ apiError }

// NotFoundError is returned for 404 Not Found (template_not_found).
type NotFoundError struct{ apiError }

// RateLimitError is returned for 429 Too Many Requests (rate_limited).
type RateLimitError struct{ apiError }

// QuotaExceededError is returned for 429 with quota_exceeded code.
type QuotaExceededError struct{ apiError }

// DailyLimitExceededError is returned for 429 with daily_limit_exceeded code.
type DailyLimitExceededError struct{ apiError }

// DownloadExpiredError is returned for 410 Gone when a download link has expired or been exhausted.
type DownloadExpiredError struct{ apiError }

// RenderError is returned for server-side rendering failures (render_failed).
type RenderError struct{ apiError }

// APIError is a generic error for unexpected or unrecognized API responses.
type APIError struct{ apiError }

// newError creates an apiError with the given fields.
func newError(code, message string, status int, docs string) apiError {
	return apiError{code: code, message: message, status: status, docs: docs}
}

// errorFromResponse maps an API error code to the appropriate typed error.
func errorFromResponse(status int, resp apiErrorResponse) FolioPDFError {
	code := resp.Error.Code
	msg := resp.Error.Message
	docs := resp.Error.Docs
	e := newError(code, msg, status, docs)

	switch code {
	case "invalid_request":
		return &ValidationError{e}
	case "unauthorized", "key_not_found":
		return &AuthenticationError{e}
	case "template_not_purchased":
		return &PaymentRequiredError{e}
	case "template_not_found":
		return &NotFoundError{e}
	case "rate_limited":
		return &RateLimitError{e}
	case "quota_exceeded":
		return &QuotaExceededError{e}
	case "daily_limit_exceeded":
		return &DailyLimitExceededError{e}
	case "download_expired":
		return &DownloadExpiredError{e}
	case "render_failed":
		return &RenderError{e}
	default:
		return &APIError{e}
	}
}
