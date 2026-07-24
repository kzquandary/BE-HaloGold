package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/dto"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/middleware"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/response"
	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// TransactionHandler translates buy, sell, and ledger HTTP requests into
// transaction use-case calls.
type TransactionHandler struct{ transactions inbound.TransactionUseCase }

// NewTransactionHandler creates a transaction handler backed by the supplied use case.
func NewTransactionHandler(transactions inbound.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{transactions: transactions}
}

// Buy handles POST /buy. It reads the authenticated user, validates the rupiah
// amount, invokes TransactionUseCase.Buy, and returns the created BUY transaction.
func (h *TransactionHandler) Buy(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}

	var req dto.BuyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}
	tx, err := h.transactions.Buy(c.Request.Context(), inbound.BuyCommand{UserID: userID, Amount: req.Amount})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "gold purchase completed successfully", dto.MapTransaction(tx))
}

// Sell handles POST /sell. It parses the decimal string into fixed-point grams,
// invokes TransactionUseCase.Sell, and returns the created SELL transaction.
func (h *TransactionHandler) Sell(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}

	var req dto.SellRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.WriteBindingError(c, err)
		return
	}
	gram, err := valueobject.ParseGram(req.Gram.String())
	if err != nil || !gram.IsPositive() {
		response.WriteError(c, apperror.New(apperror.CodeInvalidGram, "gram must be greater than zero and use at most four decimal places"))
		return
	}

	tx, err := h.transactions.Sell(c.Request.Context(), inbound.SellCommand{UserID: userID, Gram: gram})
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, "gold sale completed successfully", dto.MapTransaction(tx))
}

// ListMine handles GET /transactions and returns only the authenticated user's
// paginated ledger entries.
func (h *TransactionHandler) ListMine(c *gin.Context) {
	userID, ok := middleware.UserID(c)
	if !ok {
		response.Failure(c, http.StatusUnauthorized, "UNAUTHORIZED", "authentication is required", nil)
		return
	}
	page, limit, err := parsePagination(c)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	result, err := h.transactions.ListByUser(c.Request.Context(), userID, page, limit)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "transactions retrieved successfully", dto.MapTransactionList(result))
}

// ListAll handles GET /admin/transactions and returns the administrator-facing
// paginated ledger across all users.
func (h *TransactionHandler) ListAll(c *gin.Context) {
	page, limit, err := parsePagination(c)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	result, err := h.transactions.ListAll(c.Request.Context(), page, limit)
	if err != nil {
		response.WriteError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "all transactions retrieved successfully", dto.MapTransactionList(result))
}

// parsePagination validates page and limit query parameters and rejects
// non-numeric, non-positive, or excessive values before they reach the use case.
func parsePagination(c *gin.Context) (int, int, error) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return 0, 0, apperror.WithDetails(apperror.New(apperror.CodeValidation, "invalid pagination"), []map[string]string{{"field": "page", "reason": "must be a positive integer"}})
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		return 0, 0, apperror.WithDetails(apperror.New(apperror.CodeValidation, "invalid pagination"), []map[string]string{{"field": "limit", "reason": "must be an integer between 1 and 100"}})
	}
	return page, limit, nil
}
