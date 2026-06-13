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

// ============================================================================
// 5xx Server Errors
// ============================================================================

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

// NewBadGatewayError returns a 502 Bad Gateway error when the server, while acting as a gateway or proxy, receives an invalid response from an upstream server.
func NewBadGatewayError(upstreamService string) HTTPError {
	return NewHTTPError(
		http.StatusBadGateway,
		"Received an invalid response from an upstream server.",
		"Bad_Gateway_Error",
		map[string]string{"upstream_service": upstreamService},
		"The issue is with an external dependency. Try again later or contact support.",
	)
}

// NewServiceUnavailableError returns a 503 Service Unavailable error when the server is temporarily overloaded or down for maintenance.
func NewServiceUnavailableError(reason string) HTTPError {
	return NewHTTPError(
		http.StatusServiceUnavailable,
		"The service is currently unavailable: "+reason,
		"Service_Unavailable_Error",
		nil,
		"Please try again later once the service has been restored.",
	)
}

// ============================================================================
// 4xx Client Errors: Auth, Routing & Limits
// ============================================================================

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

// NewForbiddenError returns a 403 Forbidden error when the client is authenticated
// but does not have the necessary permissions to access the resource or perform the action.
func NewForbiddenError(reason string) HTTPError {
	return NewHTTPError(
		http.StatusForbidden,
		"Forbidden access: "+reason,
		"Forbidden_Error",
		nil,
		"Ensure your account has the correct roles or permissions for this action.",
	)
}

// NewNotFoundError returns a 404 Not Found error when the requested resource or endpoint does not exist.
func NewNotFoundError(resource, identifier string) HTTPError {
	details := map[string]string{"resource": resource}
	if identifier != "" {
		details["identifier"] = identifier
	}
	return NewHTTPError(
		http.StatusNotFound,
		fmt.Sprintf("The requested %s was not found.", resource),
		"Not_Found_Error",
		details,
		"Verify the resource identifier and URL, then try again.",
	)
}

// NewMethodNotAllowedError returns a 405 Method Not Allowed error when the HTTP method is not supported by the endpoint.
func NewMethodNotAllowedError(method string) HTTPError {
	return NewHTTPError(
		http.StatusMethodNotAllowed,
		fmt.Sprintf("The HTTP method '%s' is not allowed for this route.", method),
		"Method_Not_Allowed_Error",
		map[string]string{"method": method},
		"Check the API documentation for the correct HTTP method (e.g., GET, POST, PUT, DELETE).",
	)
}

// NewUnsupportedMediaTypeError returns a 415 Unsupported Media Type error when the Content-Type header is missing or incorrect.
func NewUnsupportedMediaTypeError(providedType, expectedType string) HTTPError {
	return NewHTTPError(
		http.StatusUnsupportedMediaType,
		fmt.Sprintf("Unsupported media type: '%s'.", providedType),
		"Unsupported_Media_Type_Error",
		map[string]string{"provided": providedType, "expected": expectedType},
		fmt.Sprintf("Ensure the 'Content-Type' header is set to '%s'.", expectedType),
	)
}

// NewTooManyRequestsError returns a 429 Too Many Requests error when the client has exceeded their rate limit.
func NewTooManyRequestsError(retryAfterSec int) HTTPError {
	details := map[string]string{}
	if retryAfterSec > 0 {
		details["retry_after_seconds"] = fmt.Sprintf("%d", retryAfterSec)
	}
	return NewHTTPError(
		http.StatusTooManyRequests,
		"Rate limit exceeded.",
		"Too_Many_Requests_Error",
		details,
		"Please slow down and retry your request after the specified time.",
	)
}

// ============================================================================
// 4xx Client Errors: Request Body & Validation
// ============================================================================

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

// ============================================================================
// 4xx Client Errors: JSON Processing
// ============================================================================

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

// ============================================================================
// 4xx Client Errors: Parameters
// ============================================================================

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

// ============================================================================
// 4xx Client Errors: State & Conflicts
// ============================================================================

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
