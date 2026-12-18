// Package apperr defines the errors services return. The error middleware turns
// them into HTTP responses, so status codes are decided in one place.
package apperr

import "net/http"

// Error is a failure that is safe to show to the caller.
type Error struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// BadRequest is for malformed input.
func BadRequest(msg string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: msg}
}

// Unauthorized is for a missing or invalid identity.
func Unauthorized(msg string) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: msg}
}

// Forbidden is for a known identity without the right.
func Forbidden(msg string) *Error {
	return &Error{Status: http.StatusForbidden, Code: "forbidden", Message: msg}
}

// NotFound is also used for records of another tenant, so their existence is not revealed.
func NotFound(what string) *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: what + " not found"}
}

// Conflict is for a valid request that clashes with current data.
func Conflict(msg string) *Error {
	return &Error{Status: http.StatusConflict, Code: "conflict", Message: msg}
}

// TooLarge is for uploads over the limit.
func TooLarge(msg string) *Error {
	return &Error{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: msg}
}

// Unsupported is for file types that are not accepted.
func Unsupported(msg string) *Error {
	return &Error{Status: http.StatusUnsupportedMediaType, Code: "unsupported_type", Message: msg}
}

// TooMany is for rate limits.
func TooMany(msg string) *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: msg}
}

// Invalid is for well-formed input that fails validation.
func Invalid(fields map[string]string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Some fields need attention", Fields: fields}
}

// Field is Invalid for a single field.
func Field(name, msg string) *Error { return Invalid(map[string]string{name: msg}) }
