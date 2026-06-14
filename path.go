package httpx

import (
	"strconv"

	"github.com/google/uuid"
)

// getPathParam is an internal helper that retrieves a path parameter by key from the Go 1.22+ request context.
// It returns a MissingParamError if the key does not exist.
func getPathParam(c *Ctx, key string) (string, error) {
	value := c.Req.PathValue(key)
	if value == "" {
		return "", NewMissingParamError(key)
	}
	return value, nil
}

// GetIntFromPath retrieves a URL path parameter and parses it as a standard integer.
// Returns an IncorrectParamTypeError if parsing fails.
func (c *Ctx) GetIntFromPath(key string) (int, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.Atoi(v)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeInt, "expected a valid integer")
	}
	return n, nil
}

// GetIntFromPathOrDefault retrieves a URL path parameter as an integer, falling back to the provided default if missing or invalid.
func (c *Ctx) GetIntFromPathOrDefault(key string, def int) int {
	return withDefault(func() (int, error) { return c.GetIntFromPath(key) }, def)
}

// GetInt32FromPath retrieves a URL path parameter and strictly parses it as a 32-bit integer.
func (c *Ctx) GetInt32FromPath(key string) (int32, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.Atoi(v)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeInt32, "expected a valid 32-bit integer")
	}
	return int32(n), nil
}

// GetInt32FromPathOrDefault retrieves a URL path parameter as a 32-bit integer, falling back to the provided default on failure.
func (c *Ctx) GetInt32FromPathOrDefault(key string, def int32) int32 {
	return withDefault(func() (int32, error) { return c.GetInt32FromPath(key) }, def)
}

// GetInt64FromPath retrieves a URL path parameter and strictly parses it as a 64-bit integer.
func (c *Ctx) GetInt64FromPath(key string) (int64, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.ParseInt(v, 10, 64)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeInt64, "expected a valid 64-bit integer")
	}
	return int64(n), nil
}

// GetInt64FromPathOrDefault retrieves a URL path parameter as a 64-bit integer, falling back to the provided default on failure.
func (c *Ctx) GetInt64FromPathOrDefault(key string, def int64) int64 {
	return withDefault(func() (int64, error) { return c.GetInt64FromPath(key) }, def)
}

// GetUint32FromPath retrieves a URL path parameter and strictly parses it as an unsigned 32-bit integer.
func (c *Ctx) GetUint32FromPath(key string) (uint32, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.ParseUint(v, 10, 32)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeUint32, "expected a valid unsigned integer")
	}
	return uint32(n), nil
}

// GetUint32FromPathOrDefault retrieves a URL path parameter as an unsigned 32-bit integer, falling back to the default on failure.
func (c *Ctx) GetUint32FromPathOrDefault(key string, def uint32) uint32 {
	return withDefault(func() (uint32, error) { return c.GetUint32FromPath(key) }, def)
}

// GetBoolFromPath retrieves a URL path parameter and parses it as a boolean (accepts "true", "false", "1", "0").
func (c *Ctx) GetBoolFromPath(key string) (bool, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return false, err
	}
	b, convErr := strconv.ParseBool(v)
	if convErr != nil {
		return false, NewIncorrectParamTypeError(key, v, ParamTypeBool, "expected true or false")
	}
	return b, nil
}

// GetBoolFromPathOrDefault retrieves a URL path parameter as a boolean, falling back to the provided default on failure.
func (c *Ctx) GetBoolFromPathOrDefault(key string, def bool) bool {
	return withDefault(func() (bool, error) { return c.GetBoolFromPath(key) }, def)
}

// GetStringFromPath retrieves a raw string URL path parameter directly.
func (c *Ctx) GetStringFromPath(key string) (string, error) {
	return getPathParam(c, key)
}

// GetStringFromPathOrDefault retrieves a raw string URL path parameter, returning the provided default if the parameter is missing.
func (c *Ctx) GetStringFromPathOrDefault(key, def string) string {
	v, err := getPathParam(c, key)
	if err != nil {
		return def
	}
	return v
}

// GetUUIDFromPath retrieves a URL path parameter and strictly parses it as a UUID.
// Returns an IncorrectParamTypeError if parsing fails.
func (c *Ctx) GetUUIDFromPath(key string) (uuid.UUID, error) {
	v, err := getPathParam(c, key)
	if err != nil {
		return uuid.Nil, err
	}

	u, convErr := uuid.Parse(v)
	if convErr != nil {
		// Note: You will need to define ParamTypeUUID in your constants where ParamTypeInt is defined.
		// Alternatively, you can pass a string literal like "uuid" if you aren't strictly enforcing the type variable.
		return uuid.Nil, NewIncorrectParamTypeError(key, v, ParamTypeUUID, "expected a valid UUID")
	}

	return u, nil
}

// GetUUIDFromPathOrDefault retrieves a URL path parameter as a UUID, falling back to the provided default on failure.
func (c *Ctx) GetUUIDFromPathOrDefault(key string, def uuid.UUID) uuid.UUID {
	return withDefault(func() (uuid.UUID, error) { return c.GetUUIDFromPath(key) }, def)
}
