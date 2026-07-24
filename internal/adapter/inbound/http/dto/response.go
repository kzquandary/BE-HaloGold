package dto

import (
	"encoding/json"
	"time"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/domain/entity"
)

// PriceData defines the stable HTTP response representation used by JSON and Swagger documentation.
type PriceData struct {
	ID           int64  `json:"id"`
	Price        int64  `json:"price"`
	BuybackPrice int64  `json:"buyback_price"`
	Currency     string `json:"currency"`
	Unit         string `json:"unit"`
	EffectiveAt  string `json:"effective_at"`
	CreatedAt    string `json:"created_at"`
}

// TransactionData defines the stable HTTP response representation used by JSON and Swagger documentation.
type TransactionData struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Type      string      `json:"type"`
	Amount    int64       `json:"amount"`
	Gram      json.Number `json:"gram"`
	Price     int64       `json:"price"`
	CreatedAt string      `json:"created_at"`
}

// PaginationData defines the stable HTTP response representation used by JSON and Swagger documentation.
type PaginationData struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// TransactionListData defines the stable HTTP response representation used by JSON and Swagger documentation.
type TransactionListData struct {
	Items      []TransactionData `json:"items"`
	Pagination PaginationData    `json:"pagination"`
}

// MapUser converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapUser(u entity.User) UserData {
	return UserData{ID: u.ID, Name: u.Name, Email: u.Email, Role: string(u.Role), CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: u.UpdatedAt.UTC().Format(time.RFC3339)}
}

// MapToken converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapToken(t entity.TokenPair) TokenData {
	return TokenData{AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: t.TokenType, AccessExpiresAt: t.AccessExpiresAt.UTC().Format(time.RFC3339), RefreshExpiresAt: t.RefreshExpiresAt.UTC().Format(time.RFC3339)}
}

// MapAuth converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapAuth(r inbound.AuthResult) AuthData {
	t := MapToken(r.Token)
	return AuthData{User: MapUser(r.User), AccessToken: t.AccessToken, RefreshToken: t.RefreshToken, TokenType: t.TokenType, AccessExpiresAt: t.AccessExpiresAt, RefreshExpiresAt: t.RefreshExpiresAt}
}

// MapPrice converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapPrice(p entity.GoldPrice) PriceData {
	return PriceData{ID: p.ID, Price: p.BuyPrice, BuybackPrice: p.BuybackPrice, Currency: p.Currency, Unit: p.Unit, EffectiveAt: p.EffectiveAt.UTC().Format(time.RFC3339), CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339)}
}

// MapTransaction converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapTransaction(t entity.Transaction) TransactionData {
	return TransactionData{ID: t.ID, UserID: t.UserID, Type: string(t.Type), Amount: t.Amount, Gram: json.Number(t.Gram.String()), Price: t.UnitPrice, CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339)}
}

// MapTransactionList converts a domain or application value into its HTTP response DTO without exposing core-layer types directly.
func MapTransactionList(v inbound.TransactionList) TransactionListData {
	items := make([]TransactionData, 0, len(v.Items))
	for _, it := range v.Items {
		items = append(items, MapTransaction(it))
	}
	return TransactionListData{Items: items, Pagination: PaginationData{Page: v.Pagination.Page, Limit: v.Pagination.Limit, Total: v.Pagination.Total, TotalPages: v.Pagination.TotalPages}}
}
