package usecase

import (
	"context"
	"testing"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// TestMandatoryTransactionValidationAndListing covers the validation and
// transaction-history paths that support the mandatory buy, sell, and list APIs.
func TestMandatoryTransactionValidationAndListing(t *testing.T) {
	ctx := context.Background()
	repo := &memoryTx{}
	prices := &memoryPrice{active: entity.GoldPrice{ID: 1, BuyPrice: 100_000, BuybackPrice: 90_000}}
	svc := NewTransactionService(repo, fakeTxUOW{repo}, prices, silentLogger{})

	if _, err := svc.Buy(ctx, inbound.BuyCommand{UserID: 0, Amount: 100_000}); code(err) != apperror.CodeInvalidAmount {
		t.Fatalf("invalid buy code = %v, want %s", code(err), apperror.CodeInvalidAmount)
	}
	if _, err := svc.Sell(ctx, inbound.SellCommand{UserID: 1}); code(err) != apperror.CodeInvalidGram {
		t.Fatalf("invalid sell code = %v, want %s", code(err), apperror.CodeInvalidGram)
	}
	if _, err := svc.Buy(ctx, inbound.BuyCommand{UserID: 1, Amount: 100_000}); err != nil {
		t.Fatalf("buy: %v", err)
	}

	list, err := svc.ListByUser(ctx, 1, 0, 500)
	if err != nil {
		t.Fatalf("list by user: %v", err)
	}
	if len(list.Items) != 1 || list.Pagination.Page != 1 || list.Pagination.Limit != 100 || list.Pagination.TotalPages != 1 {
		t.Fatalf("unexpected user list: %+v", list)
	}
	all, err := svc.ListAll(ctx, 0, 0)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all.Items) != 1 || all.Pagination.Limit != 20 {
		t.Fatalf("unexpected all list: %+v", all)
	}
}

// TestMandatoryPriceErrorsAndValidation verifies the public price dependency
// and rejects price configurations that cannot support buy and sell operations.
func TestMandatoryPriceErrorsAndValidation(t *testing.T) {
	ctx := context.Background()
	empty := &memoryPrice{}
	transactions := NewTransactionService(&memoryTx{}, fakeTxUOW{&memoryTx{}}, empty, silentLogger{})
	if _, err := transactions.Buy(ctx, inbound.BuyCommand{UserID: 1, Amount: 1}); code(err) != apperror.CodePriceNotConfigured {
		t.Fatalf("missing price code = %v, want %s", code(err), apperror.CodePriceNotConfigured)
	}

	prices := &memoryPrice{}
	service := NewPriceService(prices, silentLogger{})
	if _, err := service.GetActive(ctx); code(err) != apperror.CodePriceNotConfigured {
		t.Fatalf("missing active price code = %v, want %s", code(err), apperror.CodePriceNotConfigured)
	}
	if _, err := service.Update(ctx, inbound.UpdatePriceCommand{BuyPrice: 0, BuybackPrice: 1, CreatedBy: 1}); code(err) != apperror.CodeInvalidPrice {
		t.Fatalf("zero price code = %v, want %s", code(err), apperror.CodeInvalidPrice)
	}
	if _, err := service.Update(ctx, inbound.UpdatePriceCommand{BuyPrice: 10, BuybackPrice: 11, CreatedBy: 1}); code(err) != apperror.CodeInvalidPrice {
		t.Fatalf("invalid spread code = %v, want %s", code(err), apperror.CodeInvalidPrice)
	}
	updated, err := service.Update(ctx, inbound.UpdatePriceCommand{BuyPrice: 10, BuybackPrice: 9, CreatedBy: 1})
	if err != nil || updated.ID == 0 {
		t.Fatalf("update price = %+v, %v", updated, err)
	}
}

// TestMandatoryTransactionMathBoundaries protects rounding and invalid operand handling.
func TestMandatoryTransactionMathBoundaries(t *testing.T) {
	if got, err := mulDivRound(1, 1, 2); err != nil || got != 1 {
		t.Fatalf("half-up rounding = %d, %v", got, err)
	}
	if _, err := mulDivRound(-1, 1, 1); code(err) != apperror.CodeValidation {
		t.Fatalf("negative operand code = %v", code(err))
	}
	if _, err := mulDivRound(1, 1, 0); code(err) != apperror.CodeValidation {
		t.Fatalf("zero divisor code = %v", code(err))
	}
	gram, _ := valueobject.ParseGram("1.0000")
	if !gram.IsPositive() {
		t.Fatal("expected positive gram")
	}
}

// TestAuthenticationAndSeedFailurePaths covers authentication checks and the
// bootstrap data path used before the mandatory API endpoints are served.
func TestAuthenticationAndSeedFailurePaths(t *testing.T) {
	ctx := context.Background()
	users := newMemoryUsers()
	refresh := newMemoryRefresh()
	tokens := newFakeTokens()
	auth := NewAuthService(users, refresh, fakeAuthUOW{users, refresh}, fakeHasher{}, tokens, silentLogger{})

	if _, err := auth.Register(ctx, inbound.RegisterCommand{Name: "", Email: "a@example.com", Password: "short"}); code(err) != apperror.CodeValidation {
		t.Fatalf("invalid registration code = %v", code(err))
	}
	if _, err := auth.Login(ctx, inbound.LoginCommand{Email: "unknown@example.com", Password: "Password123!"}); code(err) != apperror.CodeInvalidCredentials {
		t.Fatalf("unknown login code = %v", code(err))
	}
	registered, err := auth.Register(ctx, inbound.RegisterCommand{Name: "Ari", Email: "ari@example.com", Password: "Password123!"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := auth.Login(ctx, inbound.LoginCommand{Email: "ari@example.com", Password: "wrong"}); code(err) != apperror.CodeInvalidCredentials {
		t.Fatalf("wrong password code = %v", code(err))
	}
	if _, err := auth.Refresh(ctx, "not-a-refresh-token"); code(err) != apperror.CodeInvalidToken {
		t.Fatalf("invalid refresh code = %v", code(err))
	}
	if err := auth.Logout(ctx, registered.User.ID, ""); code(err) != apperror.CodeValidation {
		t.Fatalf("empty logout code = %v", code(err))
	}
	if _, err := auth.GetProfile(ctx, 999); code(err) != apperror.CodeNotFound {
		t.Fatalf("missing profile code = %v", code(err))
	}
	if profile, err := auth.GetProfile(ctx, registered.User.ID); err != nil || profile.Email != "ari@example.com" {
		t.Fatalf("profile = %+v, %v", profile, err)
	}

	seedUsers := newMemoryUsers()
	seedPrices := &memoryPrice{}
	seed := NewSeedService(seedUsers, seedPrices, fakeHasher{}, silentLogger{})
	input := SeedInput{AdminName: " Admin ", AdminEmail: " ADMIN@example.com ", AdminPassword: "Admin123!", GoldBuyPrice: 1_945_200, GoldBuybackPrice: 1_900_000}
	if err := seed.Run(ctx, input); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if seedPrices.active.ID == 0 || len(seedUsers.byID) != 1 {
		t.Fatalf("seed output = price=%+v users=%+v", seedPrices.active, seedUsers.byID)
	}
	if err := seed.Run(ctx, input); err != nil {
		t.Fatalf("idempotent seed: %v", err)
	}
}
