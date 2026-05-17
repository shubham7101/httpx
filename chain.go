package httpx

import "net/http"

// MiddlewareFunc defines the signature for middleware that wraps an httpx.HandlerFunc.
// It allows intercepting, modifying, logging, or halting HTTP requests before they reach the handler.
type MiddlewareFunc func(HandlerFunc) HandlerFunc

// Chain represents a sequence of httpx middlewares designed to be executed in a specific order.
type Chain struct {
	middlewares []MiddlewareFunc
}

// NewChain creates a new middleware chain initialized with the provided middlewares.
// Middlewares will be executed sequentially in the exact order they are provided here
// (outside-in execution).
func NewChain(m ...MiddlewareFunc) Chain {
	return Chain{middlewares: append([]MiddlewareFunc(nil), m...)}
}

// Append creates a new Chain by adding the specified middlewares to the end of the current chain.
// This is useful for extending global or base middleware chains for specific route groups.
func (c Chain) Append(m ...MiddlewareFunc) Chain {
	newMws := make([]MiddlewareFunc, 0, len(c.middlewares)+len(m))
	newMws = append(newMws, c.middlewares...)
	newMws = append(newMws, m...)
	return Chain{middlewares: newMws}
}

// Then applies the middleware chain to the provided final handler.
// It resolves the chain by wrapping the handler in reverse order, returning a single,
// cohesive HandlerFunc that executes the middlewares sequentially before the handler.
func (c Chain) Then(h HandlerFunc) HandlerFunc {
	for i := len(c.middlewares) - 1; i >= 0; i-- {
		h = c.middlewares[i](h)
	}
	return h
}

// ThenWrap is a convenience method that chains the middleware to the provided handler
// and immediately wraps it into a standard http.HandlerFunc. This makes the custom
// handler directly compatible with standard Go routers like go-chi or standard mux.
func (c Chain) ThenWrap(h HandlerFunc) http.HandlerFunc {
	return Wrap(c.Then(h))
}
