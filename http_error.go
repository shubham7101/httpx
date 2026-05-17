package httpx

import (
	"fmt"
	"net/http"
)

// HTTPError represents a structured, serializable HTTP error response.
//
// It contains the HTTP status code, a human-readable message, an optional error type
// for client-side routing, and additional contextual details that can be encoded to
// JSON for API responses.
type HTTPError struct {
	Code        int               `json:"code"`
	Message     string            `json:"message"`
	ErrorType   string            `json:"type,omitempty"`
	Details     map[string]string `json:"details,omitempty"`
	Resolution  string            `json:"resolution,omitempty"`
	OriginalErr error             `json:"-"`
}

// Error implements the standard Go error interface, returning the human-readable message.
func (e HTTPError) Error() string { return e.Message }

// Unwrap returns the original underlying error for compatibility with standard errors.Is and errors.As.
func (e HTTPError) Unwrap() error { return e.OriginalErr }

// WithErr attaches an underlying error to the HTTPError and returns a modified copy.
// Useful for preserving internal error traces while returning a safe API error.
func (e HTTPError) WithErr(err error) HTTPError {
	e.OriginalErr = err
	return e
}

// WithDetail adds or replaces a key-value pair in the Details map.
// This is useful for attaching field-specific validation errors or trace IDs to the response.
func (e HTTPError) WithDetail(key, value string) HTTPError {
	if e.Details == nil {
		e.Details = make(map[string]string)
	}
	e.Details[key] = value
	return e
}

// StatusCode returns the HTTP status code associated with this HTTPError.
func (e HTTPError) StatusCode() int { return e.Code }

// FromError safely converts any standard Go error into an HTTPError.
// If the error is already an HTTPError, it is returned as-is. Otherwise, it is wrapped in an InternalServerError.
func FromError(err error) HTTPError {
	if apiErr, ok := err.(HTTPError); ok {
		return apiErr
	}
	return NewInternalServerError(err.Error()).WithErr(err)
}

// NewHTTPError creates a custom HTTPError with full context, including code, message, type, details, and resolution.
func NewHTTPError(code int, message, errorType string, details map[string]string, resolution string) HTTPError {
	return HTTPError{
		Code:       code,
		Message:    message,
		ErrorType:  errorType,
		Details:    details,
		Resolution: resolution,
	}
}

// General Errors

// NewInternalServerError returns a 500 Internal Server Error for unexpected server-side faults.
func NewInternalServerError(details string) HTTPError {
	return NewHTTPError(
		http.StatusInternalServerError,
		"An unexpected error occurred on the server.",
		"Internal_Server_Error",
		map[string]string{"details": details},
		"Contact support if the problem persists.",
	)
}

var noContentError = HTTPError{
	Code:       http.StatusBadRequest,
	Message:    "The requested content was not found.",
	ErrorType:  "No_Content_Error",
	Details:    nil,
	Resolution: "Try changing the request parameter.",
}

// NewNoContentError returns a 400 Bad Request when expected resource content is missing.
func NewNoContentError() HTTPError {
	return noContentError
}

// NewEmptyBodyError returns a 400 Bad Request when the HTTP request body is completely empty.
func NewEmptyBodyError() HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		"Request body must not be empty.",
		"Empty_Body_Error",
		nil,
		"Provide a valid request body.",
	)
}

// NewUnauthorizedAccessError returns a 401 Unauthorized error indicating failed or missing authentication credentials.
func NewUnauthorizedAccessError(reason string) HTTPError {
	return NewHTTPError(
		http.StatusUnauthorized,
		"Unauthorized access: "+reason,
		"Unauthorized_Error",
		nil,
		"Provide valid authentication credentials.",
	)
}

// NewMalformedBodyError returns a 400 Bad Request when the body syntax is fundamentally malformed (e.g., bad JSON syntax).
func NewMalformedBodyError(offset int64) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		fmt.Sprintf("Malformed request body at character %d.", offset),
		"Malformed_Body_Error",
		map[string]string{"offset": fmt.Sprintf("%d", offset)},
		"Ensure the request body is correctly formatted.",
	)
}

// NewUnexpectedEOFError returns a 400 Bad Request for an incomplete or truncated request body.
func NewUnexpectedEOFError() HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		"The request body ended unexpectedly.",
		"Unexpected_EOF_Error",
		nil,
		"Ensure the complete body is sent with the request.",
	)
}

// NewRequestTooLargeError returns a 413 Payload Too Large error when the body exceeds the configured maximum byte limit.
func NewRequestTooLargeError(limit int) HTTPError {
	return NewHTTPError(
		http.StatusRequestEntityTooLarge,
		fmt.Sprintf("Request body exceeds the %d-byte limit.", limit),
		"Request_Too_Large_Error",
		map[string]string{"limit_bytes": fmt.Sprintf("%d", limit)},
		"Reduce the request body size below the allowed limit.",
	)
}

// NewExtraDataError returns a 400 Bad Request when multiple JSON objects or trailing garbage data are sent.
func NewExtraDataError() HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		"Request body must contain only a single object.",
		"Extra_Data_Error",
		nil,
		"Remove any additional data after the first object.",
	)
}

// NewValidationError returns a 400 Bad Request detailing validation failures across one or more fields.
func NewValidationError(validationErrors map[string]string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		"Validation failed for one or more fields.",
		"Validation_Error",
		validationErrors,
		"Check the input fields for the correct values and formats.",
	)
}

// Parameter Errors

// NewInvalidParamError returns a 400 Bad Request for missing or semantically invalid route/query arguments.
func NewInvalidParamError(param, expected string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		fmt.Sprintf("The parameter '%s' is invalid.", param),
		"Invalid_Param_Error",
		map[string]string{"parameter": param, "expected": expected},
		"Ensure the argument is provided in the correct format or value.",
	)
}

// NewIncorrectParamTypeError returns a 400 Bad Request when a parameter cannot be parsed into its expected primitive type.
func NewIncorrectParamTypeError(param, value string, expectedType ParamType, extraMsg string) HTTPError {
	msg := fmt.Sprintf(
		"The parameter '%s' with value '%s' must be of type '%s'. %s",
		param, value, expectedType, extraMsg,
	)
	return NewHTTPError(
		http.StatusBadRequest,
		msg,
		"Incorrect_Param_Type_Error",
		map[string]string{"parameter": param, "value": value, "expected": string(expectedType)},
		"Ensure the parameter value matches the expected type.",
	)
}

// NewMissingParamError returns a 400 Bad Request for required but missing URL query or path parameters.
func NewMissingParamError(param string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		fmt.Sprintf("The query parameter '%s' is required but missing.", param),
		"Missing_Param_Error",
		map[string]string{"parameter": param},
		"Make sure to include the parameter in your request query.",
	)
}

// JSON Errors

// NewUnknownJSONFieldError returns a 400 Bad Request for unrecognized keys in the JSON payload (enforces strict decoding).
func NewUnknownJSONFieldError(fieldName string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		fmt.Sprintf("Unknown field '%s' in JSON body.", fieldName),
		"Unknown_JSON_Field_Error",
		map[string]string{"field": fieldName},
		"Remove or correct unrecognized keys in the JSON payload.",
	)
}

// NewInvalidJSONBodyError returns a generic 400 Bad Request when JSON is completely unparseable.
func NewInvalidJSONBodyError(detail string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		"The request body contains invalid JSON.",
		"Invalid_JSON_Body_Error",
		map[string]string{"detail": detail},
		"Ensure the request body contains valid JSON data.",
	)
}

// NewIncorrectJSONFieldTypeError returns a 400 Bad Request when a JSON field type mismatches the target Go struct type.
func NewIncorrectJSONFieldTypeError(field, expectedType string) HTTPError {
	return NewHTTPError(
		http.StatusBadRequest,
		fmt.Sprintf("Incorrect JSON type for field '%s'. Expected '%s'.", field, expectedType),
		"Incorrect_JSON_Field_Error",
		map[string]string{"field": field, "expected": expectedType},
		"Ensure the field type matches the expected schema.",
	)
}

// Conflict Errors

// NewConflictError returns a 409 Conflict error for state violations (e.g., duplicate unique keys, version mismatches).
func NewConflictError(message string, details map[string]string, resolution string) HTTPError {
	return NewHTTPError(
		http.StatusConflict,
		message,
		"Conflict_Error",
		details,
		resolution,
	)
}
