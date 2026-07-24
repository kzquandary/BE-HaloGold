package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// silentLogger represents silent logger within this package.
type silentLogger struct{}

// Trace writes a sanitized structured log entry at the trace level.
func (silentLogger) Trace(context.Context, string, map[string]any) {}

// Debug writes a sanitized structured log entry at the debug level.
func (silentLogger) Debug(context.Context, string, map[string]any) {}

// Info writes a sanitized structured log entry at the info level.
func (silentLogger) Info(context.Context, string, map[string]any) {}

// Warn writes a sanitized structured log entry at the warn level.
func (silentLogger) Warn(context.Context, string, map[string]any) {}

// Error writes a sanitized structured error log and includes the wrapped cause when present.
func (silentLogger) Error(context.Context, string, error, map[string]any) {}

// fakeHasher implements the responsibilities associated with fake hasher in this adapter or application layer.
type fakeHasher struct{}

// Hash derives a bcrypt password hash using the configured computational cost.
func (fakeHasher) Hash(v string) (string, error) { return "hash:" + v, nil }

// Compare verifies a plaintext password against its stored bcrypt hash.
func (fakeHasher) Compare(h, v string) error {
	if h != "hash:"+v {
		return errors.New("mismatch")
	}
	return nil
}

// memoryUsers represents memory users within this package.
type memoryUsers struct {
	next    int64
	byID    map[int64]entity.User
	byEmail map[string]int64
}

// newMemoryUsers performs the new memory users operation used by this package.
func newMemoryUsers() *memoryUsers {
	return &memoryUsers{next: 1, byID: map[int64]entity.User{}, byEmail: map[string]int64{}}
}

// Create persists a new aggregate and writes generated identifiers and timestamps back to the supplied entity.
func (r *memoryUsers) Create(_ context.Context, u *entity.User) error {
	if _, ok := r.byEmail[u.Email]; ok {
		return apperror.New(apperror.CodeConflict, "duplicate")
	}
	u.ID = r.next
	r.next++
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt
	r.byID[u.ID] = *u
	r.byEmail[u.Email] = u.ID
	return nil
}

// FindByEmail loads a user by normalized email and maps missing rows to an application not-found error.
func (r *memoryUsers) FindByEmail(_ context.Context, email string) (entity.User, error) {
	id, ok := r.byEmail[email]
	if !ok {
		return entity.User{}, apperror.New(apperror.CodeNotFound, "not found")
	}
	return r.byID[id], nil
}

// FindByID loads one record by its stable identifier and maps missing rows to an application not-found error.
func (r *memoryUsers) FindByID(_ context.Context, id int64) (entity.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return entity.User{}, apperror.New(apperror.CodeNotFound, "not found")
	}
	return u, nil
}

// memoryRefresh represents memory refresh within this package.
type memoryRefresh struct {
	next       int64
	byHash     map[string]entity.RefreshToken
	failCreate bool
}

// newMemoryRefresh performs the new memory refresh operation used by this package.
func newMemoryRefresh() *memoryRefresh {
	return &memoryRefresh{next: 1, byHash: map[string]entity.RefreshToken{}}
}

// Create persists a new aggregate and writes generated identifiers and timestamps back to the supplied entity.
func (r *memoryRefresh) Create(_ context.Context, t *entity.RefreshToken) error {
	if r.failCreate {
		return errors.New("create failed")
	}
	t.ID = r.next
	r.next++
	t.CreatedAt = time.Now().UTC()
	r.byHash[t.TokenHash] = *t
	return nil
}

// FindActiveByHash loads an unrevoked refresh-token record by its stored cryptographic hash.
func (r *memoryRefresh) FindActiveByHash(_ context.Context, h string) (entity.RefreshToken, error) {
	t, ok := r.byHash[h]
	if !ok || t.RevokedAt != nil {
		return entity.RefreshToken{}, apperror.New(apperror.CodeNotFound, "not found")
	}
	return t, nil
}

// Rotate performs the rotate operation for this receiver while preserving the package boundary.
func (r *memoryRefresh) Rotate(_ context.Context, old string, n *entity.RefreshToken, at time.Time) error {
	t, ok := r.byHash[old]
	if !ok || t.RevokedAt != nil {
		return apperror.New(apperror.CodeRefreshTokenRevoked, "revoked")
	}
	t.RevokedAt = &at
	r.byHash[old] = t
	return r.Create(context.Background(), n)
}

// Revoke marks the matching refresh token as revoked and treats an unknown token as not found.
func (r *memoryRefresh) Revoke(_ context.Context, h string, at time.Time) error {
	t, ok := r.byHash[h]
	if !ok || t.RevokedAt != nil {
		return apperror.New(apperror.CodeNotFound, "not found")
	}
	t.RevokedAt = &at
	r.byHash[h] = t
	return nil
}

// fakeAuthUOW represents fake auth u o w within this package.
type fakeAuthUOW struct {
	users   *memoryUsers
	refresh *memoryRefresh
}

// WithinRegistration performs the within registration operation for this receiver while preserving the package boundary.
func (u fakeAuthUOW) WithinRegistration(ctx context.Context, fn func(outbound.UserRepository, outbound.RefreshTokenRepository) error) error {
	usersCopy := *u.users
	usersCopy.byID = cloneUsers(u.users.byID)
	usersCopy.byEmail = cloneEmails(u.users.byEmail)
	refreshCopy := *u.refresh
	refreshCopy.byHash = cloneRefresh(u.refresh.byHash)
	if err := fn(&usersCopy, &refreshCopy); err != nil {
		return err
	}
	*u.users = usersCopy
	*u.refresh = refreshCopy
	return nil
}

// cloneUsers performs the clone users operation used by this package.
func cloneUsers(in map[int64]entity.User) map[int64]entity.User {
	out := map[int64]entity.User{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

// cloneEmails performs the clone emails operation used by this package.
func cloneEmails(in map[string]int64) map[string]int64 {
	out := map[string]int64{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

// cloneRefresh performs the clone refresh operation used by this package.
func cloneRefresh(in map[string]entity.RefreshToken) map[string]entity.RefreshToken {
	out := map[string]entity.RefreshToken{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

// fakeTokens represents fake tokens within this package.
type fakeTokens struct {
	mu     sync.Mutex
	n      int
	claims map[string]entity.TokenClaims
}

// newFakeTokens performs the new fake tokens operation used by this package.
func newFakeTokens() *fakeTokens { return &fakeTokens{claims: map[string]entity.TokenClaims{}} }

// GeneratePair performs the generate pair operation for this receiver while preserving the package boundary.
func (t *fakeTokens) GeneratePair(u entity.User) (entity.TokenPair, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.n++
	now := time.Now().UTC()
	a := fmt.Sprintf("access-%d", t.n)
	r := fmt.Sprintf("refresh-%d", t.n)
	j := fmt.Sprintf("jti-%d", t.n)
	t.claims[a] = entity.TokenClaims{UserID: u.ID, Role: u.Role, TokenType: "access", JTI: "a", ExpiresAt: now.Add(time.Minute)}
	t.claims[r] = entity.TokenClaims{UserID: u.ID, Role: u.Role, TokenType: "refresh", JTI: j, ExpiresAt: now.Add(time.Hour)}
	return entity.TokenPair{AccessToken: a, RefreshToken: r, TokenType: "Bearer", AccessExpiresAt: now.Add(time.Minute), RefreshExpiresAt: now.Add(time.Hour), RefreshJTI: j}, nil
}

// ParseAccessToken performs the parse access token operation for this receiver while preserving the package boundary.
func (t *fakeTokens) ParseAccessToken(raw string) (entity.TokenClaims, error) {
	c, ok := t.claims[raw]
	if !ok || c.TokenType != "access" {
		return entity.TokenClaims{}, errors.New("invalid")
	}
	return c, nil
}

// ParseRefreshToken performs the parse refresh token operation for this receiver while preserving the package boundary.
func (t *fakeTokens) ParseRefreshToken(raw string) (entity.TokenClaims, error) {
	c, ok := t.claims[raw]
	if !ok || c.TokenType != "refresh" {
		return entity.TokenClaims{}, errors.New("invalid")
	}
	return c, nil
}

// memoryPrice represents memory price within this package.
type memoryPrice struct {
	active entity.GoldPrice
	next   int64
}

// GetActive loads the single currently active gold-price record.
func (p *memoryPrice) GetActive(context.Context) (entity.GoldPrice, error) {
	if p.active.ID == 0 {
		return entity.GoldPrice{}, apperror.New(apperror.CodeNotFound, "not found")
	}
	return p.active, nil
}

// ReplaceActive performs the replace active operation for this receiver while preserving the package boundary.
func (p *memoryPrice) ReplaceActive(_ context.Context, v *entity.GoldPrice) error {
	p.next++
	v.ID = p.next
	v.CreatedAt = time.Now().UTC()
	p.active = *v
	return nil
}

// memoryTx represents memory tx within this package.
type memoryTx struct {
	next    int64
	items   []entity.Transaction
	balance valueobject.Gram
}

// Create persists a new aggregate and writes generated identifiers and timestamps back to the supplied entity.
func (r *memoryTx) Create(_ context.Context, t *entity.Transaction) error {
	r.next++
	t.ID = r.next
	t.CreatedAt = time.Now().UTC()
	r.items = append(r.items, *t)
	if t.Type == valueobject.TransactionTypeBuy {
		r.balance = r.balance.Add(t.Gram)
	} else {
		r.balance = r.balance.Sub(t.Gram)
	}
	return nil
}

// GetBalance performs the get balance operation for this receiver while preserving the package boundary.
func (r *memoryTx) GetBalance(context.Context, int64, bool) (valueobject.Gram, error) {
	return r.balance, nil
}

// ListByUser returns paginated transaction rows and the total row count for one user.
func (r *memoryTx) ListByUser(_ context.Context, id int64, _, _ int) ([]entity.Transaction, int64, error) {
	out := []entity.Transaction{}
	for _, v := range r.items {
		if v.UserID == id {
			out = append(out, v)
		}
	}
	return out, int64(len(out)), nil
}

// ListAll returns paginated transaction rows and the total row count across all users.
func (r *memoryTx) ListAll(context.Context, int, int) ([]entity.Transaction, int64, error) {
	return append([]entity.Transaction{}, r.items...), int64(len(r.items)), nil
}

// fakeTxUOW represents fake tx u o w within this package.
type fakeTxUOW struct {
	repo outbound.TransactionRepository
}

// WithinTransaction performs the within transaction operation for this receiver while preserving the package boundary.
func (u fakeTxUOW) WithinTransaction(ctx context.Context, fn func(outbound.TransactionRepository) error) error {
	return fn(u.repo)
}

// code performs the code operation used by this package.
func code(err error) apperror.Code {
	if e, ok := apperror.As(err); ok {
		return e.Code
	}
	return ""
}

// TestRegistrationIsAtomic verifies the documented behavior and guards against regression.
func TestRegistrationIsAtomic(t *testing.T) {
	users := newMemoryUsers()
	refresh := newMemoryRefresh()
	refresh.failCreate = true
	svc := NewAuthService(users, refresh, fakeAuthUOW{users, refresh}, fakeHasher{}, newFakeTokens(), silentLogger{})
	_, err := svc.Register(context.Background(), inbound.RegisterCommand{Name: "Nur Faid", Email: "nur.faid@kzquandary.com", Password: "Password123!"})
	if code(err) != apperror.CodeInternal {
		t.Fatalf("expected internal error, got %v", err)
	}
	if len(users.byID) != 0 {
		t.Fatalf("user persisted despite token failure: %+v", users.byID)
	}
}

// TestAuthLifecycle verifies the documented behavior and guards against regression.
func TestAuthLifecycle(t *testing.T) {
	users := newMemoryUsers()
	refresh := newMemoryRefresh()
	svc := NewAuthService(users, refresh, fakeAuthUOW{users, refresh}, fakeHasher{}, newFakeTokens(), silentLogger{})
	result, err := svc.Register(context.Background(), inbound.RegisterCommand{Name: " Nur Faid ", Email: " NUR.FAID@KZQUANDARY.COM ", Password: "Password123!"})
	if err != nil {
		t.Fatal(err)
	}
	if result.User.Email != "nur.faid@kzquandary.com" {
		t.Fatalf("email not normalized: %s", result.User.Email)
	}
	login, err := svc.Login(context.Background(), inbound.LoginCommand{Email: "nur.faid@kzquandary.com", Password: "Password123!"})
	if err != nil {
		t.Fatal(err)
	}
	rotated, err := svc.Refresh(context.Background(), login.Token.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Refresh(context.Background(), login.Token.RefreshToken); code(err) != apperror.CodeRefreshTokenRevoked {
		t.Fatalf("old refresh token reused: %v", err)
	}
	if err := svc.Logout(context.Background(), result.User.ID, rotated.RefreshToken); err != nil {
		t.Fatal(err)
	}
}

// TestPriceIsImmediatelyEffective verifies the documented behavior and guards against regression.
func TestPriceIsImmediatelyEffective(t *testing.T) {
	repo := &memoryPrice{}
	svc := NewPriceService(repo, silentLogger{})
	before := time.Now().UTC().Add(-time.Second)
	p, err := svc.Update(context.Background(), inbound.UpdatePriceCommand{BuyPrice: 1945200, BuybackPrice: 1900000, CreatedBy: 1})
	if err != nil {
		t.Fatal(err)
	}
	if p.EffectiveAt.Before(before) || p.EffectiveAt.After(time.Now().UTC().Add(time.Second)) {
		t.Fatalf("unexpected effective time: %s", p.EffectiveAt)
	}
}

// TestBuySellFixedPoint verifies the documented behavior and guards against regression.
func TestBuySellFixedPoint(t *testing.T) {
	repo := &memoryTx{}
	prices := &memoryPrice{active: entity.GoldPrice{ID: 1, BuyPrice: 1945200, BuybackPrice: 1900000}}
	svc := NewTransactionService(repo, fakeTxUOW{repo}, prices, silentLogger{})
	buy, err := svc.Buy(context.Background(), inbound.BuyCommand{UserID: 1, Amount: 500000})
	if err != nil {
		t.Fatal(err)
	}
	if buy.Gram.String() != "0.2570" {
		t.Fatalf("got %s", buy.Gram.String())
	}
	gram, _ := valueobject.ParseGram("0.1000")
	sell, err := svc.Sell(context.Background(), inbound.SellCommand{UserID: 1, Gram: gram})
	if err != nil {
		t.Fatal(err)
	}
	if sell.Amount != 190000 {
		t.Fatalf("got %d", sell.Amount)
	}
}

// TestSellRejectsInsufficientBalance verifies the documented behavior and guards against regression.
func TestSellRejectsInsufficientBalance(t *testing.T) {
	repo := &memoryTx{}
	repo.balance, _ = valueobject.ParseGram("0.0500")
	prices := &memoryPrice{active: entity.GoldPrice{ID: 1, BuyPrice: 1945200, BuybackPrice: 1900000}}
	svc := NewTransactionService(repo, fakeTxUOW{repo}, prices, silentLogger{})
	gram, _ := valueobject.ParseGram("0.1000")
	_, err := svc.Sell(context.Background(), inbound.SellCommand{UserID: 1, Gram: gram})
	if code(err) != apperror.CodeInsufficientBalance {
		t.Fatalf("got %v", err)
	}
}
