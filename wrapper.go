package httpx

import "net/http"

// ErrorHandler defines the function signature for centralized HTTP error handling.
// It receives the active request context and the error returned by the route handler.
type ErrorHandler func(*Ctx, error)

// Default error handler just sends a 500
var defaultErrorHandler = func(c *Ctx, err error) {
	c.Text(http.StatusInternalServerError, err.Error())
}

// Global configuration for the error handler
var errHandler = defaultErrorHandler

// SetErrorHandler overrides the default fallback error handler with a custom implementation.
// This allows projects to format and log standard or custom HTTP errors consistently
// across all API endpoints. It should be called once at application startup.
func SetErrorHandler(h ErrorHandler) {
	errHandler = h
}

// Wrap converts a custom httpx.HandlerFunc into a standard net/http HandlerFunc.
//
// It acts as the core bridge between your standard router (like go-chi) and the httpx package.
// Wrap automatically manages the lifecycle of the Ctx object (acquiring it from the sync.Pool
// and deferring its release) and intercepts any returned errors to forward them to the
// globally configured ErrorHandler.
func Wrap(h HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := AcquireCtx(w, r)
		defer ReleaseCtx(ctx)

		if err := h(ctx); err != nil {
			errHandler(ctx, err)
		}
	}
}
