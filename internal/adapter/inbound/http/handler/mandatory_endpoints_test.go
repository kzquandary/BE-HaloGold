package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/halogold/halogold-backend/internal/adapter/inbound/http/middleware"
	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// mandatoryPriceUseCase supplies deterministic price results to endpoint tests.
type mandatoryPriceUseCase struct {
	price entity.GoldPrice
	err   error
}

// GetActive returns the configured price result.
func (m mandatoryPriceUseCase) GetActive(context.Context) (entity.GoldPrice, error) {
	return m.price, m.err
}

// Update returns the configured price result without persisting it.
func (m mandatoryPriceUseCase) Update(context.Context, inbound.UpdatePriceCommand) (entity.GoldPrice, error) {
	return m.price, m.err
}

// mandatoryTransactionUseCase supplies deterministic transaction results to endpoint tests.
type mandatoryTransactionUseCase struct {
	buy     entity.Transaction
	sell    entity.Transaction
	list    inbound.TransactionList
	buyErr  error
	sellErr error
	listErr error
}

// Buy returns the configured buy result.
func (m mandatoryTransactionUseCase) Buy(context.Context, inbound.BuyCommand) (entity.Transaction, error) {
	return m.buy, m.buyErr
}

// Sell returns the configured sell result.
func (m mandatoryTransactionUseCase) Sell(context.Context, inbound.SellCommand) (entity.Transaction, error) {
	return m.sell, m.sellErr
}

// ListByUser returns the configured user-list result.
func (m mandatoryTransactionUseCase) ListByUser(context.Context, int64, int, int) (inbound.TransactionList, error) {
	return m.list, m.listErr
}

// ListAll returns the configured administrator-list result.
func (m mandatoryTransactionUseCase) ListAll(context.Context, int, int) (inbound.TransactionList, error) {
	return m.list, m.listErr
}

// mandatoryContext creates a request context, optionally populated with a user principal.
func mandatoryContext(method, path, body string, authenticated bool) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	ctx.Request = request
	if authenticated {
		ctx.Set(middleware.ContextUserID, int64(7))
	}
	return ctx, recorder
}

// responseData decodes the standard response envelope and returns its data object.
func responseData(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var response struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, recorder.Body.String())
	}
	if response.Status == "" {
		t.Fatalf("missing response status: %s", recorder.Body.String())
	}
	return response.Data
}

// TestMandatoryPriceEndpoint verifies the public price response and its safe missing-price error.
func TestMandatoryPriceEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	price := entity.GoldPrice{ID: 1, BuyPrice: 1_945_200, BuybackPrice: 1_900_000, Currency: "IDR", Unit: "gram", EffectiveAt: time.Now(), CreatedAt: time.Now()}
	handler := NewPriceHandler(mandatoryPriceUseCase{price: price})
	ctx, recorder := mandatoryContext(http.MethodGet, "/price", "", false)
	handler.GetPrice(ctx)
	data := responseData(t, recorder)
	if recorder.Code != http.StatusOK || data["price"] != float64(price.BuyPrice) {
		t.Fatalf("price response = %d %s", recorder.Code, recorder.Body.String())
	}

	missing := NewPriceHandler(mandatoryPriceUseCase{err: apperror.New(apperror.CodePriceNotConfigured, "missing")})
	ctx, recorder = mandatoryContext(http.MethodGet, "/price", "", false)
	missing.GetPrice(ctx)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing price status = %d", recorder.Code)
	}
}

// TestMandatoryBuySellEndpoints verifies successful responses and request/business validation errors.
func TestMandatoryBuySellEndpoints(t *testing.T) {
	gram, _ := valueobject.ParseGram("0.2571")
	transactions := mandatoryTransactionUseCase{
		buy:  entity.Transaction{ID: 1, UserID: 7, Type: valueobject.TransactionTypeBuy, Amount: 500_000, Gram: gram, UnitPrice: 1_945_200, CreatedAt: time.Now()},
		sell: entity.Transaction{ID: 2, UserID: 7, Type: valueobject.TransactionTypeSell, Amount: 190_000, Gram: gram, UnitPrice: 1_900_000, CreatedAt: time.Now()},
	}
	handler := NewTransactionHandler(transactions)
	ctx, recorder := mandatoryContext(http.MethodPost, "/buy", `{"amount":500000}`, true)
	handler.Buy(ctx)
	data := responseData(t, recorder)
	if recorder.Code != http.StatusCreated || data["gram"] != 0.2571 || data["price"] != float64(1_945_200) {
		t.Fatalf("buy response = %d %s", recorder.Code, recorder.Body.String())
	}

	ctx, recorder = mandatoryContext(http.MethodPost, "/buy", `{"amount":0}`, true)
	handler.Buy(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid buy status = %d", recorder.Code)
	}
	ctx, recorder = mandatoryContext(http.MethodPost, "/buy", `{"amount":500000}`, false)
	handler.Buy(ctx)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated buy status = %d", recorder.Code)
	}
	failingBuy := NewTransactionHandler(mandatoryTransactionUseCase{buyErr: apperror.New(apperror.CodeInvalidAmount, "invalid")})
	ctx, recorder = mandatoryContext(http.MethodPost, "/buy", `{"amount":500000}`, true)
	failingBuy.Buy(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("rejected buy status = %d", recorder.Code)
	}

	ctx, recorder = mandatoryContext(http.MethodPost, "/sell", `{"gram":0.2571}`, true)
	handler.Sell(ctx)
	data = responseData(t, recorder)
	if recorder.Code != http.StatusCreated || data["amount"] != float64(190_000) {
		t.Fatalf("sell response = %d %s", recorder.Code, recorder.Body.String())
	}

	ctx, recorder = mandatoryContext(http.MethodPost, "/sell", `{"gram":"0"}`, true)
	handler.Sell(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid sell status = %d", recorder.Code)
	}
	ctx, recorder = mandatoryContext(http.MethodPost, "/sell", `{"gram":0.2571}`, false)
	handler.Sell(ctx)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated sell status = %d", recorder.Code)
	}
	failingSell := NewTransactionHandler(mandatoryTransactionUseCase{sellErr: apperror.New(apperror.CodeInsufficientBalance, "insufficient")})
	ctx, recorder = mandatoryContext(http.MethodPost, "/sell", `{"gram":0.2571}`, true)
	failingSell.Sell(ctx)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("rejected sell status = %d", recorder.Code)
	}
}

// TestMandatoryTransactionsEndpoint verifies the authenticated transaction-list response.
func TestMandatoryTransactionsEndpoint(t *testing.T) {
	gram, _ := valueobject.ParseGram("0.1000")
	handler := NewTransactionHandler(mandatoryTransactionUseCase{list: inbound.TransactionList{
		Items:      []entity.Transaction{{ID: 3, UserID: 7, Type: valueobject.TransactionTypeBuy, Amount: 100_000, Gram: gram, UnitPrice: 1_000_000, CreatedAt: time.Now()}},
		Pagination: inbound.Pagination{Page: 1, Limit: 20, Total: 1, TotalPages: 1},
	}})
	ctx, recorder := mandatoryContext(http.MethodGet, "/transactions?page=1&limit=20", "", true)
	handler.ListMine(ctx)
	data := responseData(t, recorder)
	if recorder.Code != http.StatusOK || len(data["items"].([]any)) != 1 {
		t.Fatalf("transactions response = %d %s", recorder.Code, recorder.Body.String())
	}

	ctx, recorder = mandatoryContext(http.MethodGet, "/transactions?page=zero", "", true)
	handler.ListMine(ctx)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid pagination status = %d", recorder.Code)
	}
	ctx, recorder = mandatoryContext(http.MethodGet, "/transactions", "", false)
	handler.ListMine(ctx)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated transactions status = %d", recorder.Code)
	}
	failing := NewTransactionHandler(mandatoryTransactionUseCase{listErr: apperror.New(apperror.CodeInternal, "failed")})
	ctx, recorder = mandatoryContext(http.MethodGet, "/transactions", "", true)
	failing.ListMine(ctx)
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("failed transactions status = %d", recorder.Code)
	}
}
