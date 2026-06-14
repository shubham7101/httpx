package httpx

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// getQueryParam is an internal helper that retrieves a raw string query parameter by key.
// It returns a MissingParamError if the key does not exist or is empty in the query string.
func getQueryParam(q url.Values, key string) (string, error) {
	value := q.Get(key)
	if value == "" {
		return "", NewMissingParamError(key)
	}
	return value, nil
}

// GetInt retrieves a query parameter by key and strictly parses it as a standard base-10 integer.
// It returns an IncorrectParamTypeError if the parameter exists but cannot be parsed.
func (c *Ctx) GetInt(key string) (int, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.Atoi(v)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeInt, "expected a valid integer")
	}
	return n, nil
}

// GetIntOrDefault retrieves an integer query parameter, returning the provided default value
// if the parameter is missing or fails to parse.
func (c *Ctx) GetIntOrDefault(key string, def int) int {
	return withDefault(func() (int, error) { return c.GetInt(key) }, def)
}

// GetInt32 retrieves a query parameter by key and strictly parses it as a 32-bit integer.
// It returns an IncorrectParamTypeError if the parsing fails.
func (c *Ctx) GetInt32(key string) (int32, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.Atoi(v)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeInt32, "expected a valid integer")
	}
	return int32(n), nil
}

// GetInt32OrDefault retrieves a 32-bit integer query parameter, falling back to the default
// if the parameter is missing or invalid.
func (c *Ctx) GetInt32OrDefault(key string, def int32) int32 {
	return withDefault(func() (int32, error) { return c.GetInt32(key) }, def)
}

// GetInt64 retrieves a query parameter by key and strictly parses it as a 64-bit integer.
// It returns an IncorrectParamTypeError if the parsing fails.
func (c *Ctx) GetInt64(key string) (int64, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.ParseInt(v, 10, 64)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeUint32, "expected a valid 64-bit integer")
	}
	return n, nil
}

// GetInt64OrDefault retrieves a 64-bit integer query parameter, falling back to the default
// if the parameter is missing or invalid.
func (c *Ctx) GetInt64OrDefault(key string, def int64) int64 {
	return withDefault(func() (int64, error) { return c.GetInt64(key) }, def)
}

// GetUint32 retrieves a query parameter by key and strictly parses it as an unsigned 32-bit integer.
// It returns an IncorrectParamTypeError if the parsing fails or if the value is negative.
func (c *Ctx) GetUint32(key string) (uint32, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return 0, err
	}
	n, convErr := strconv.ParseUint(v, 10, 32)
	if convErr != nil {
		return 0, NewIncorrectParamTypeError(key, v, ParamTypeUint32, "expected a valid unsigned integer")
	}
	return uint32(n), nil
}

// GetUint32OrDefault retrieves an unsigned 32-bit integer query parameter, falling back to the default
// if the parameter is missing or invalid.
func (c *Ctx) GetUint32OrDefault(key string, def uint32) uint32 {
	return withDefault(func() (uint32, error) { return c.GetUint32(key) }, def)
}

// GetBool retrieves a boolean query parameter by key.
// It accepts standard boolean string representations (e.g., "true", "false", "1", "0").
// Returns an IncorrectParamTypeError if the value is not a recognized boolean format.
func (c *Ctx) GetBool(key string) (bool, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return false, err
	}
	b, convErr := strconv.ParseBool(v)
	if convErr != nil {
		return false, NewIncorrectParamTypeError(key, v, ParamTypeBool, "expected true or false")
	}
	return b, nil
}

// GetBoolOrDefault retrieves a boolean query parameter, returning the provided default value
// if the parameter is missing or cannot be parsed.
func (c *Ctx) GetBoolOrDefault(key string, def bool) bool {
	return withDefault(func() (bool, error) { return c.GetBool(key) }, def)
}

// GetString retrieves a raw string query parameter by key.
// It returns a MissingParamError if the key is not present in the URL query.
func (c *Ctx) GetString(key string) (string, error) {
	return getQueryParam(c.query, key)
}

// GetStringOrDefault retrieves a raw string query parameter, returning the provided default
// if the key is not present in the URL query.
func (c *Ctx) GetStringOrDefault(key, def string) string {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return def
	}
	return v
}

// GetStringList retrieves a query parameter and splits it into a slice of strings using the provided delimiter.
// This is useful for parsing comma-separated lists (e.g., "?tags=go,web,api").
func (c *Ctx) GetStringList(key, delim string) ([]string, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return nil, err
	}
	return strings.Split(v, delim), nil
}

// GetTime retrieves a time query parameter and parses it according to the specified layout format
// (e.g., time.RFC3339). It returns an InvalidParamError if the string does not match the layout.
func (c *Ctx) GetTime(key, layout string) (time.Time, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return time.Time{}, err
	}
	t, parseErr := time.Parse(layout, v)
	if parseErr != nil {
		return time.Time{}, NewInvalidParamError(key, "expected time layout "+layout)
	}
	return t, nil
}

// GetTimeOrDefault retrieves and parses a time query parameter, returning the provided default
// if the parameter is missing or does not match the layout format.
func (c *Ctx) GetTimeOrDefault(key, layout string, def time.Time) time.Time {
	return withDefault(func() (time.Time, error) { return c.GetTime(key, layout) }, def)
}

// getPositiveUint32 is an internal helper specifically designed for pagination parameters.
// It enforces that the parsed 64-bit integer is strictly greater than 0.
func (c *Ctx) getPositiveUint32(key string) (int64, error) {
	n, err := c.GetInt64(key)
	if err != nil {
		return 0, err
	}
	if n < 1 {
		return 0, NewInvalidParamError(key, "must be greater than 0")
	}
	return n, nil
}

// GetPage is a convenience method that retrieves the "page" query parameter.
// It ensures the value is a positive integer (greater than 0), returning an error otherwise.
func (c *Ctx) GetPage() (int64, error) {
	return c.getPositiveUint32("page")
}

// GetPageOrDefault retrieves the "page" query parameter, returning the provided default
// if the parameter is missing, invalid, or less than 1.
func (c *Ctx) GetPageOrDefault(def int64) int64 {
	return withDefault(func() (int64, error) { return c.GetPage() }, def)
}

// GetPerPage is a convenience method that retrieves the "per_page" limit query parameter.
// It ensures the value is a positive integer (greater than 0), returning an error otherwise.
func (c *Ctx) GetPerPage() (int64, error) {
	return c.getPositiveUint32("per_page")
}

// GetPerPageOrDefault retrieves the "per_page" query parameter, returning the provided default
// if the parameter is missing, invalid, or less than 1.
func (c *Ctx) GetPerPageOrDefault(def int64) int64 {
	return withDefault(func() (int64, error) { return c.GetPerPage() }, def)
}

// GetUUID retrieves a query parameter by key and strictly parses it as a UUID.
// It returns an IncorrectParamTypeError if the parameter exists but cannot be parsed.
func (c *Ctx) GetUUID(key string) (uuid.UUID, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return uuid.Nil, err
	}

	u, convErr := uuid.Parse(v)
	if convErr != nil {
		return uuid.Nil, NewIncorrectParamTypeError(key, v, ParamTypeUUID, "expected a valid UUID")
	}

	return u, nil
}

// GetUUIDOrDefault retrieves a UUID query parameter, returning the provided default
// if the parameter is missing or fails to parse.
func (c *Ctx) GetUUIDOrDefault(key string, def uuid.UUID) uuid.UUID {
	return withDefault(func() (uuid.UUID, error) { return c.GetUUID(key) }, def)
}

// GetUUIDList retrieves a query parameter, splits it using the provided delimiter,
// and parses each element as a UUID. Useful for comma-separated ID filters (e.g., "?ids=uuid1,uuid2").
func (c *Ctx) GetUUIDList(key, delim string) ([]uuid.UUID, error) {
	v, err := getQueryParam(c.query, key)
	if err != nil {
		return nil, err
	}

	strList := strings.Split(v, delim)
	uuidList := make([]uuid.UUID, 0, len(strList))

	for _, s := range strList {
		u, convErr := uuid.Parse(s)
		if convErr != nil {
			return nil, NewIncorrectParamTypeError(key, s, ParamTypeUUID, "expected a valid UUID in list")
		}
		uuidList = append(uuidList, u)
	}

	return uuidList, nil
}
