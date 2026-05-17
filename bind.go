package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const maxBytes = 1_048_576 // 1MB

// BindJSON safely parses a JSON request body into the provided destination pointer (dst).
//
// It enforces strict JSON decoding by:
//   - Limiting the request body size to 1MB to prevent memory exhaustion (OOM) attacks.
//   - Disallowing unknown fields to ensure the client payload exactly matches the target struct.
//   - Mapping standard decoding errors (e.g., syntax errors, type mismatches, empty bodies)
//     into structured httpx error types for consistent API error responses.
//   - Rejecting requests that contain multiple concatenated JSON objects or trailing garbage data.
func (c *Ctx) BindJSON(dst any) error {
	c.Req.Body = http.MaxBytesReader(c.Writer, c.Req.Body, maxBytes)

	dec := json.NewDecoder(c.Req.Body)
	dec.DisallowUnknownFields()

	if e := dec.Decode(dst); e != nil {
		var (
			syntaxErr        *json.SyntaxError
			unmarshalTypeErr *json.UnmarshalTypeError
			invalidUnmarshal *json.InvalidUnmarshalError
		)

		switch {
		case errors.As(e, &syntaxErr):
			return NewMalformedBodyError(syntaxErr.Offset)

		case errors.Is(e, io.ErrUnexpectedEOF):
			return NewUnexpectedEOFError()

		case errors.As(e, &unmarshalTypeErr):
			field := unmarshalTypeErr.Field
			expected := unmarshalTypeErr.Type.String()
			return NewIncorrectJSONFieldTypeError(field, expected)

		case errors.Is(e, io.EOF):
			return NewEmptyBodyError()

		case strings.HasPrefix(e.Error(), "json: unknown field "):
			field := strings.TrimPrefix(e.Error(), "json: unknown field ")
			return NewUnknownJSONFieldError(field[1 : len(field)-1])

		case e.Error() == "http: request body too large":
			return NewRequestTooLargeError(maxBytes)

		case errors.As(e, &invalidUnmarshal):
			panic(e) // developer bug: dst is not a pointer

		default:
			return NewInvalidJSONBodyError(e.Error())
		}
	}

	if e := dec.Decode(&struct{}{}); e != io.EOF {
		return NewExtraDataError()
	}

	return nil
}
