package response

import "github.com/gin-gonic/gin"

// Envelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type Envelope struct {
	Status  string `json:"status" example:"success"`
	Message string `json:"message" example:"request completed successfully"`
	Data    any    `json:"data"`
}

// ErrorData defines the stable HTTP response representation used by JSON and Swagger documentation.
type ErrorData struct {
	Code   string `json:"code" example:"VALIDATION_ERROR"`
	Errors any    `json:"errors,omitempty"`
}

// FieldError represents field error within this package.
type FieldError struct {
	Field  string `json:"field" example:"amount"`
	Reason string `json:"reason" example:"must be greater than zero"`
}

// Success writes the standard successful API envelope with the supplied HTTP status, message, and data payload.
func Success(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, Envelope{Status: "success", Message: message, Data: data})
}

// Failure writes the standard error API envelope with a stable code, safe message, and optional details.
func Failure(c *gin.Context, statusCode int, code, message string, details any) {
	var data any
	if details == nil {
		data = ErrorData{Code: code}
	} else {
		data = ErrorData{Code: code, Errors: details}
	}
	c.JSON(statusCode, Envelope{Status: "error", Message: message, Data: data})
}
