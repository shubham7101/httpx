package httpx

import (
	"encoding/json"
	"net/http"
)

// Write writes raw bytes to the HTTP response body alongside the specified HTTP status code.
// It returns an error if the underlying connection fails during the write operation.
func (c *Ctx) Write(status int, v []byte) error {
	c.Status(status)
	_, err := c.Writer.Write(v)
	return err
}

// JSON writes a JSON-encoded response with the given HTTP status code.
//
// It automatically sets the "Content-Type" header to "application/json; charset=utf-8".
// It explicitly disables HTML escaping (so characters like <, >, and & remain intact),
// resulting in cleaner API output for clients.
func (c *Ctx) JSON(status int, v any) error {
	c.ContentType(MIMEApplicationJSONCharsetUTF8)
	c.Status(status)

	enc := json.NewEncoder(c.Writer)
	enc.SetEscapeHTML(false)

	return enc.Encode(v)
}

// Text writes a raw, plain-text response with the given HTTP status code.
//
// It automatically sets the "Content-Type" header to "text/plain; charset=utf-8".
func (c *Ctx) Text(status int, msg string) error {
	return c.ContentType(MIMETextPlainCharsetUTF8).Write(status, []byte(msg))
}

// HTML writes an HTML-formatted response with the given HTTP status code.
//
// It automatically sets the "Content-Type" header to "text/html; charset=utf-8".
// Ensure the provided string is safe and sanitized to prevent XSS vulnerabilities.
func (c *Ctx) HTML(status int, html string) error {
	return c.ContentType(MIMETextHTMLCharsetUTF8).Write(status, []byte(html))
}

// NoContent sends a response containing only the HTTP status code and headers, with an empty body.
//
// This is commonly used for HTTP 204 (No Content) responses after a successful DELETE,
// or HTTP 304 (Not Modified) responses for caching.
func (c *Ctx) NoContent(status int) error {
	c.Status(status)
	return nil
}

// Redirect sends an HTTP redirect response instructing the client to navigate to the provided URL.
//
// It automatically sets the "Location" header. If the provided status code falls outside
// the valid 3xx redirection range, it defaults to HTTP 302 (Found).
func (c *Ctx) Redirect(status int, url string) {
	if status < 300 || status > 399 {
		status = http.StatusFound
	}
	http.Redirect(c.Writer, c.Req, url, status)
}

// Status writes an HTTP status code to the response header without sending any body content.
//
// This method returns the *Ctx pointer, allowing it to be chained with other response methods
// (e.g., c.Status(200).ContentType("...")).
func (c *Ctx) Status(status int) *Ctx {
	c.Writer.WriteHeader(status)
	return c
}

// ContentType appends a "Content-Type" header to the HTTP response.
//
// This method returns the *Ctx pointer, allowing for fluent chaining before writing the response body.
func (c *Ctx) ContentType(contentType string) *Ctx {
	c.Writer.Header().Add(HeaderContentType, contentType)
	return c
}
