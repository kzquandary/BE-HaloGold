package apperror

import (
	"errors"
	"fmt"
)

// Code identifies a stable application error category independently of HTTP
// status codes, transport protocols, and infrastructure libraries.
type Code string

const (
	// CodeValidation indicates malformed or incomplete client input.
	CodeValidation Code = "VALIDATION_ERROR"
	// CodeNotFound indicates that a requested resource does not exist.
	CodeNotFound Code = "NOT_FOUND"
	// CodeConflict indicates a uniqueness or state conflict.
	CodeConflict Code = "CONFLICT"
	// CodeUnauthorized indicates that authentication is missing or invalid.
	CodeUnauthorized Code = "UNAUTHORIZED"
	// CodeForbidden indicates that an authenticated principal lacks permission.
	CodeForbidden Code = "FORBIDDEN"
	// CodeInvalidCredentials indicates an email/password authentication failure.
	CodeInvalidCredentials Code = "INVALID_CREDENTIALS"
	// CodeInvalidToken indicates a malformed, expired, or incorrectly typed token.
	CodeInvalidToken Code = "INVALID_TOKEN"
	// CodeRefreshTokenRevoked indicates a refresh token that is unknown, revoked,
	// expired, or already consumed during rotation.
	CodeRefreshTokenRevoked Code = "REFRESH_TOKEN_REVOKED"
	// CodeInvalidAmount indicates a non-positive or unrepresentable rupiah amount.
	CodeInvalidAmount Code = "INVALID_AMOUNT"
	// CodeInvalidGram indicates a non-positive or malformed gold weight.
	CodeInvalidGram Code = "INVALID_GRAM"
	// CodeInsufficientBalance indicates that a sale exceeds the user's ledger balance.
	CodeInsufficientBalance Code = "INSUFFICIENT_BALANCE"
	// CodePriceNotConfigured indicates that no active internal gold price exists.
	CodePriceNotConfigured Code = "PRICE_NOT_CONFIGURED"
	// CodeInvalidPrice indicates an invalid buy/buyback price combination.
	CodeInvalidPrice Code = "INVALID_PRICE"
	// CodeInternal indicates an unexpected technical failure hidden from clients.
	CodeInternal Code = "INTERNAL_ERROR"
)

// Error carries a stable code and safe message for delivery adapters while
// retaining an optional technical cause for logs and structured safe details.
type Error struct {
	Code    Code
	Message string
	Cause   error
	Details any
}

// Error returns the safe message and includes the wrapped cause for internal
// diagnostics. HTTP adapters must not expose the resulting string directly for
// CodeInternal failures.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

// Unwrap exposes the technical cause to errors.Is and errors.As.
func (e *Error) Unwrap() error { return e.Cause }

// New creates an application error without a technical cause.
func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// Wrap creates an application error that preserves a technical cause for logs
// while exposing a separate safe public message.
func Wrap(code Code, message string, cause error) *Error {
	return &Error{Code: code, Message: message, Cause: cause}
}

// WithDetails returns a shallow copy of an application error with structured
// safe details, such as field-validation results.
func WithDetails(err *Error, details any) *Error {
	if err == nil {
		return nil
	}
	copy := *err
	copy.Details = details
	return &copy
}

// As extracts an application Error from an arbitrary wrapped error chain.
func As(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}
