package httpx

// withDefault is an internal generic utility that executes a function returning a value and an error.
// If the function returns an error, it swallows the error and returns the provided fallback (def) value.
// This is heavily utilized internally by the Get*OrDefault request parsing helpers.
func withDefault[T any](fn func() (T, error), def T) T {
	v, err := fn()
	if err != nil {
		return def
	}
	return v
}
