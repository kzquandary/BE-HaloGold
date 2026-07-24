package dto

// UpdatePriceRequest defines the validated HTTP request body for the corresponding endpoint.
type UpdatePriceRequest struct {
	BuyPrice     int64 `json:"price" binding:"required,gt=0" example:"1945200"`
	BuybackPrice int64 `json:"buyback_price" binding:"required,gt=0" example:"1900000"`
}
