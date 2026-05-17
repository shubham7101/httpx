package httpx

import "errors"

// NoValidatorErr is returned by BindJSONAndValidate when a global validator
// has not been configured via SetValidator prior to calling the method.
var NoValidatorErr = errors.New("no validator provided")

// Validator defines the interface for struct validation.
// Implementing this interface allows developers to seamlessly plug their preferred
// validation engine (e.g., go-playground/validator) into the httpx package.
type Validator interface {
	ValidateStruct(any) error
}

var globalValidator Validator

// SetValidator injects a global Validator instance into the httpx package.
// This must be called at application startup before using BindJSONAndValidate.
func SetValidator(v Validator) {
	globalValidator = v
}

// BindJSONAndValidate safely decodes the request body into the provided destination (dst)
// and immediately runs struct validation against it using the globally configured Validator.
//
// It returns NoValidatorErr if SetValidator was never called, or structured HTTPError types
// if JSON parsing or struct validation fails.
func (c *Ctx) BindJSONAndValidate(dst any) error {
	if globalValidator == nil {
		return NoValidatorErr
	}

	if err := c.BindJSON(dst); err != nil {
		return err
	}

	if err := globalValidator.ValidateStruct(dst); err != nil {
		return err
	}

	return nil
}
