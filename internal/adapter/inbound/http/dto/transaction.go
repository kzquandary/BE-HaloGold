package dto

import "encoding/json"

// BuyRequest defines the validated HTTP request body for the corresponding endpoint.
type BuyRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0" example:"500000"`
}

// SellRequest defines the validated HTTP request body for the corresponding endpoint.
type SellRequest struct {
	Gram json.Number `json:"gram" binding:"required" swaggertype:"number" example:"1.0000"`
}
