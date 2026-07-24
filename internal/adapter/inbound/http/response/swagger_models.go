package response

import "github.com/halogold/halogold-backend/internal/adapter/inbound/http/dto"

// AuthEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type AuthEnvelope struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Data    dto.AuthData `json:"data"`
}

// TokenEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type TokenEnvelope struct {
	Status  string        `json:"status"`
	Message string        `json:"message"`
	Data    dto.TokenData `json:"data"`
}

// UserEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type UserEnvelope struct {
	Status  string       `json:"status"`
	Message string       `json:"message"`
	Data    dto.UserData `json:"data"`
}

// PriceEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type PriceEnvelope struct {
	Status  string        `json:"status"`
	Message string        `json:"message"`
	Data    dto.PriceData `json:"data"`
}

// TransactionEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type TransactionEnvelope struct {
	Status  string              `json:"status"`
	Message string              `json:"message"`
	Data    dto.TransactionData `json:"data"`
}

// TransactionListEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type TransactionListEnvelope struct {
	Status  string                  `json:"status"`
	Message string                  `json:"message"`
	Data    dto.TransactionListData `json:"data"`
}

// ErrorEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type ErrorEnvelope struct {
	Status  string    `json:"status"`
	Message string    `json:"message"`
	Data    ErrorData `json:"data"`
}

// HealthData defines the stable HTTP response representation used by JSON and Swagger documentation.
type HealthData struct {
	Status   string `json:"status"`
	Database string `json:"database"`
	Version  string `json:"version"`
}

// HealthEnvelope defines the stable HTTP response representation used by JSON and Swagger documentation.
type HealthEnvelope struct {
	Status  string     `json:"status"`
	Message string     `json:"message"`
	Data    HealthData `json:"data"`
}
