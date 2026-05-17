package httpx

import (
	"net/http"
	"sync"
)

// HandlerFunc defines the signature for middleware and route handlers.
//
// It receives a pointer to the current *Ctx and returns an error.
// Returning an error will automatically trigger the router’s configured ErrorHandler.
type HandlerFunc func(*Ctx) error

// Ctx represents the context of a single HTTP request.
//
// It wraps the standard http.ResponseWriter and http.Request objects and provides
// unified helper methods for query parsing, response writing, and middleware flow control.
type Ctx struct {
	Writer http.ResponseWriter
	Req    *http.Request

	query map[string][]string
}

// ctxPool is an internal sync.Pool used to reuse *Ctx objects,
// drastically minimizing heap allocations and improving performance under high load.
var ctxPool = sync.Pool{
	New: func() any {
		return &Ctx{}
	},
}

// AcquireCtx retrieves a context from the pool and initializes it
// for a new incoming request lifecycle.
func AcquireCtx(w http.ResponseWriter, r *http.Request) *Ctx {
	ctx := ctxPool.Get().(*Ctx)
	ctx.Writer = w
	ctx.Req = r
	ctx.query = r.URL.Query()
	return ctx
}

// ReleaseCtx resets and returns a *Ctx to the sync pool.
//
// This MUST be called at the end of a request lifecycle to prevent memory leaks
// and allow the object to be reused by future requests.
func ReleaseCtx(ctx *Ctx) {
	ctx.Writer = nil
	ctx.Req = nil
	ctx.query = nil
	ctxPool.Put(ctx)
}
