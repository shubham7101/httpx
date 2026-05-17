# httpx

`httpx` is a lightweight, high-performance HTTP utility package for Go.

It bridges the gap between Go's minimalist standard library (`net/http`) and heavy web frameworks by providing a custom context wrapper (`httpx.Ctx`), structured error handling, strict JSON binding, and fluent middleware chaining—all with zero external dependencies.

It is designed to work perfectly alongside standard routers like [`go-chi/chi`](https://github.com/go-chi/chi) or Go 1.22's standard `http.ServeMux`.

## Features

- 🚀 **High Performance:** Uses `sync.Pool` for Context reuse to minimize heap allocations.
- 🛡️ **Strict JSON Binding:** Protects against OOM attacks (1MB limit) and disallows unknown JSON fields.
- ✅ **Agnostic Validation:** Plug in your favorite validation engine (e.g., `go-playground/validator`).
- 🔗 **Fluent Middleware:** Clean, predictable middleware chaining (`NewChain().ThenWrap()`).
- 🧰 **Type-Safe Parsers:** Effortlessly parse query strings and Go 1.22 path parameters.
- 🚨 **Structured Errors:** Centralized, JSON-serializable error handling out of the box.

---

## Installation

```bash
go get [github.com/yourusername/httpx](https://github.com/yourusername/httpx)
```

_(Requires Go 1.22+ for standard library `PathValue` support)_

---

## Quick Start

Here is a complete example of setting up a server, configuring the global error handler, and defining a route using `go-chi`.

```go
package main

import (
	"net/http"
	"[github.com/go-chi/chi/v5](https://github.com/go-chi/chi/v5)"
	"[github.com/yourusername/httpx](https://github.com/yourusername/httpx)"
)

// 1. Define your custom handler returning an error
func GetUser(c *httpx.Ctx) error {
	// Parse path parameter /users/{id}
	userID, err := c.GetIntFromPath("id")
	if err != nil {
		return err // Automatically triggers the global error handler
	}

	// Send JSON response
	return c.JSON(http.StatusOK, map[string]any{
		"id": userID,
		"name": "Alice",
	})
}

func main() {
	// (Optional) Set a custom global error handler
	httpx.SetErrorHandler(func(c *httpx.Ctx, err error) {
		if httpErr, ok := err.(httpx.HTTPError); ok {
			c.JSON(httpErr.Code, httpErr)
			return
		}
		c.Text(http.StatusInternalServerError, "Something went wrong")
	})

	r := chi.NewRouter()

	// 2. Wrap your handler into a standard http.HandlerFunc
	r.Get("/users/{id}", httpx.Wrap(GetUser))

	http.ListenAndServe(":8080", r)
}
```

---

## Core Concepts

### 1. The `httpx.Ctx` Wrapper

Instead of dealing with `http.ResponseWriter` and `*http.Request` separately, your handlers will accept a single `*httpx.Ctx`. Handlers must return an `error`.

```go
func CreateRecord(c *httpx.Ctx) error {
    return c.NoContent(http.StatusCreated)
}
```

### 2. Request Parsing

`httpx` provides safe, type-cast helpers for both URL Query parameters and Go 1.22 Path parameters.

**Path Parameters:**

```go
id, err := c.GetIntFromPath("id")
name := c.GetStringFromPathOrDefault("name", "anonymous")
```

**Query Parameters:**

```go
limit := c.GetPerPageOrDefault(50) // Returns 50 if missing or invalid
isActive, err := c.GetBool("active")
```

### 3. JSON Binding & Validation

`httpx` enforces strict JSON decoding. To use validation, inject your validator of choice at application startup.

**Setup Validation (e.g., using `go-playground/validator`):**

```go
type MyValidator struct {
    validate *validator.Validate
}
func (v MyValidator) ValidateStruct(dst any) error {
    return v.validate.Struct(dst)
}

// In main.go:
httpx.SetValidator(MyValidator{validate: validator.New()})
```

**Use in Handler:**

```go
func UpdateUser(c *httpx.Ctx) error {
    var payload struct {
        Email string `json:"email" validate:"required,email"`
    }

    // Safely reads (max 1MB), strictly decodes, and validates the struct
    if err := c.BindJSONAndValidate(&payload); err != nil {
        return err
    }

    return c.JSON(http.StatusOK, payload)
}
```

### 4. Middleware Chaining

Middlewares in `httpx` wrap handlers directly. Use `httpx.NewChain()` to apply middlewares in a clean, readable order (executing left-to-right).

```go
// Define a middleware
func RequireAuth(next httpx.HandlerFunc) httpx.HandlerFunc {
    return func(c *httpx.Ctx) error {
        if c.Req.Header.Get("Authorization") == "" {
            return httpx.NewUnauthorizedAccessError("missing token")
        }
        return next(c)
    }
}

// Apply the chain in your router
router.Get("/protected", httpx.NewChain(
    RequireAuth,
    LoggerMiddleware,
).ThenWrap(ProtectedHandler))
```

### 5. Structured Error Responses

Never write boilerplate error JSON again. Return one of the predefined `httpx.HTTPError` constructors, and the wrapper will handle the rest.

```go
func DeleteItem(c *httpx.Ctx) error {
    id, err := c.GetIntFromPath("id")
    if err != nil {
        // Automatically formats a 400 Bad Request indicating the parameter issue
        return err
    }

    if id == 1 {
        // Return a custom 409 Conflict error
        return httpx.NewConflictError("Cannot delete admin user", nil, "Contact support.")
    }

    return c.NoContent(http.StatusNoContent)
}
```

---

## Built-in Predefined Errors

The package comes with several pre-configured, standard REST errors.

- `NewInternalServerError(details)` -> `500`
- `NewEmptyBodyError()` -> `400`
- `NewMalformedBodyError(offset)` -> `400`
- `NewRequestTooLargeError(limit)` -> `413`
- `NewUnauthorizedAccessError(reason)` -> `401`
- `NewMissingParamError(param)` -> `400`
- `NewIncorrectParamTypeError(param, val, expected, msg)` -> `400`
- `NewConflictError(msg, details, resolution)` -> `409`

_To add custom context to any error before returning, use `.WithDetail()` or `.WithErr()`:_

```go
return httpx.NewInternalServerError("db connection failed").WithErr(actualErr)
```

## License

MIT
