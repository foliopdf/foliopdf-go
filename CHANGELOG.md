# Changelog

## 0.1.0 (2026-04-01)

### Features

**Render methods** — all return `([]byte, error)`:
- `Render` — HTML to PDF
- `RenderMarkdown` — Markdown to PDF with template variables
- `RenderTemplate` — Stored template rendering

**PDF operations:**
- `Manipulate` — merge, split, rotate PDFs
- `Extract` — extract text, metadata, and page info from PDFs

**Trial endpoints** — no API key required, watermarked output:
- `Try` — trial HTML render
- `TryMarkdown` — trial Markdown render
- `TryExtract` — trial text extraction

**Stored mode** — returns download URL instead of bytes:
- `RenderStored`, `RenderMarkdownStored`, `RenderTemplateStored`
- `ManipulateStored`, `TryStored`, `TryMarkdownStored`
- `Download` — retrieve stored PDF by token

**Error types:**
- `ValidationError`, `AuthenticationError`, `PaymentRequiredError`
- `NotFoundError`, `RateLimitError`, `QuotaExceededError`
- `DailyLimitExceededError`, `DownloadExpiredError`
- `RenderError`, `APIError`

**Client features:**
- Automatic retry on 5xx (once, after 1 second)
- 60-second default timeout
- Context cancellation support
- Client-side input validation
- `Close()` for resource cleanup
- Zero external dependencies
