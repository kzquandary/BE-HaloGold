package response

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
)

// WriteError records the internal error on Gin context, maps application codes to HTTP status codes, and returns a safe standardized error envelope.
func WriteError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	_ = c.Error(err)
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		Failure(c, http.StatusBadRequest, string(apperror.CodeValidation), "request validation failed", mapValidationErrors(validationErrors))
		return
	}
	if appErr, ok := apperror.As(err); ok {
		status := statusForCode(appErr.Code)
		message := appErr.Message
		if appErr.Code == apperror.CodeInternal {
			message = "an internal server error occurred"
		}
		Failure(c, status, string(appErr.Code), message, appErr.Details)
		return
	}
	Failure(c, http.StatusInternalServerError, string(apperror.CodeInternal), "an internal server error occurred", nil)
}

// statusForCode translates transport-independent application error codes into HTTP status codes.
func statusForCode(code apperror.Code) int {
	switch code {
	case apperror.CodeValidation, apperror.CodeInvalidAmount, apperror.CodeInvalidGram, apperror.CodeInvalidPrice:
		return http.StatusBadRequest
	case apperror.CodeUnauthorized, apperror.CodeInvalidCredentials, apperror.CodeInvalidToken, apperror.CodeRefreshTokenRevoked:
		return http.StatusUnauthorized
	case apperror.CodeForbidden:
		return http.StatusForbidden
	case apperror.CodeNotFound, apperror.CodePriceNotConfigured:
		return http.StatusNotFound
	case apperror.CodeConflict:
		return http.StatusConflict
	case apperror.CodeInsufficientBalance:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// mapValidationErrors converts validator failures into deterministic field-level API details.
func mapValidationErrors(validationErrors validator.ValidationErrors) []FieldError {
	result := make([]FieldError, 0, len(validationErrors))
	for _, fieldError := range validationErrors {
		field := fieldError.Field()
		if parent := fieldError.StructField(); parent != "" {
			field = parent
		}
		result = append(result, FieldError{Field: toSnakeCase(field), Reason: validationReason(fieldError)})
	}
	return result
}

// validationReason converts validator tags into readable and stable client messages.
func validationReason(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return "must contain at least " + fieldError.Param() + " characters"
	case "max":
		return "must contain at most " + fieldError.Param() + " characters"
	case "gt":
		return "must be greater than " + fieldError.Param()
	default:
		return "is invalid"
	}
}

// toSnakeCase converts Go field names into JSON-style snake_case field identifiers.
func toSnakeCase(value string) string {
	if value == "" {
		return value
	}
	var builder strings.Builder
	for i, r := range value {
		if i > 0 && r >= 'A' && r <= 'Z' {
			builder.WriteByte('_')
		}
		builder.WriteRune(r)
	}
	return strings.ToLower(builder.String())
}

// WriteBindingError converts JSON decoding and validator errors into deterministic client-facing field errors.
func WriteBindingError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		WriteError(c, err)
		return
	}
	_ = c.Error(err)
	Failure(c, http.StatusBadRequest, string(apperror.CodeValidation), "invalid JSON request body", nil)
}
