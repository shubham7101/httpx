package httpx

import "context"

// Context returns the underlying standard library context.Context from the active HTTP request.
func (c *Ctx) Context() context.Context {
	return c.Req.Context()
}

// Set attaches a key-value pair to the underlying request context.
// This is primarily used within middleware to pass request-scoped data (like user IDs or trace IDs)
// down to the final handler.
func (c *Ctx) Set(key any, val any) {
	c.Req = c.Req.WithContext(context.WithValue(c.Req.Context(), key, val))
}

// Get retrieves a value from the underlying request context by its key.
// It returns nil if the key does not exist.
func (c *Ctx) Get(key any) any {
	return c.Req.Context().Value(key)
}
