package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/dto"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/middleware"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/inbound"
)

// PriceHandler translates price-related HTTP requests into application use-case calls.
type PriceHandler struct{ prices inbound.PriceUseCase }

// NewPriceHandler creates a price handler backed by the supplied use case.
func NewPriceHandler(prices inbound.PriceUseCase) *PriceHandler { return &PriceHandler{prices: prices} }

// GetPrice handles GET /price and returns the currently active internal gold price.
func (h *PriceHandler) GetPrice(c *gin.Context) {
	price, err := h.prices.GetActive(c.Request.Context())
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "gold price retrieved successfully", dto.MapPrice(price))
}

// UpdatePrice handles PUT /admin/price. Authentication and role middleware
// guarantee an administrator principal before this handler validates and updates the price.
func (h *PriceHandler) UpdatePrice(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}

	var req dto.UpdatePriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}
	price, err := h.prices.Update(c.Request.Context(), inbound.UpdatePriceCommand{
		BuyPrice: req.BuyPrice, BuybackPrice: req.BuybackPrice, CreatedBy: userID,
	})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "gold price updated successfully", dto.MapPrice(price))
}
