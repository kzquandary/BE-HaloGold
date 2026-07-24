package usecase

import (
	"context"
	"math/big"

	"github.com/halogold/halogold-backend/internal/application/port/inbound"
	"github.com/halogold/halogold-backend/internal/application/port/outbound"
	"github.com/halogold/halogold-backend/internal/domain/apperror"
	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// maxPageSize limits repository workload and response size for one transaction query.
const maxPageSize = 100

// TransactionService implements buy, sell, and transaction-history business
// rules while depending only on repository and logging ports.
type TransactionService struct {
	transactions outbound.TransactionRepository
	uow          outbound.TransactionUnitOfWork
	prices       outbound.GoldPriceRepository
	logger       outbound.Logger
}

// NewTransactionService creates a transaction service with explicit persistence,
// unit-of-work, price, and logging dependencies.
func NewTransactionService(
	transactions outbound.TransactionRepository,
	uow outbound.TransactionUnitOfWork,
	prices outbound.GoldPriceRepository,
	logger outbound.Logger,
) *TransactionService {
	return &TransactionService{transactions: transactions, uow: uow, prices: prices, logger: logger}
}

// Buy validates a rupiah amount, obtains the active buy price, converts the
// amount to fixed-point grams, and atomically stores a BUY ledger entry.
func (s *TransactionService) Buy(ctx context.Context, command inbound.BuyCommand) (entity.Transaction, error) {
	if command.UserID <= 0 || command.Amount <= 0 {
		return entity.Transaction{}, apperror.New(apperror.CodeInvalidAmount, "amount must be greater than zero")
	}

	// Read one price snapshot and use that same value for calculation, storage,
	// response, and future auditability.
	price, err := s.activePrice(ctx)
	if err != nil {
		return entity.Transaction{}, err
	}

	// amount / price produces grams. GramScale preserves exactly four decimal
	// places, and mulDivRound prevents int64 overflow during intermediate math.
	units, err := mulDivRound(command.Amount, valueobject.GramScale, price.BuyPrice)
	if err != nil || units <= 0 {
		return entity.Transaction{}, apperror.New(
			apperror.CodeInvalidAmount,
			"amount is too small or too large for four-decimal gram precision",
		)
	}

	transaction := entity.Transaction{
		UserID: command.UserID, Type: valueobject.TransactionTypeBuy,
		Amount: command.Amount, Gram: valueobject.NewGramFromUnits(units),
		UnitPrice: price.BuyPrice,
	}
	if err := s.uow.WithinTransaction(ctx, func(repository outbound.TransactionRepository) error {
		return repository.Create(ctx, &transaction)
	}); err != nil {
		return entity.Transaction{}, apperror.Wrap(apperror.CodeInternal, "failed to store buy transaction", err)
	}

	s.logger.Info(ctx, "gold purchase completed", map[string]any{
		"user_id": command.UserID, "transaction_id": transaction.ID,
		"amount": command.Amount, "gram": transaction.Gram.String(),
	})
	return transaction, nil
}

// Sell validates the requested weight, obtains the active buyback price, locks
// and checks the user's ledger balance, and atomically stores a SELL entry.
func (s *TransactionService) Sell(ctx context.Context, command inbound.SellCommand) (entity.Transaction, error) {
	if command.UserID <= 0 || !command.Gram.IsPositive() {
		return entity.Transaction{}, apperror.New(apperror.CodeInvalidGram, "gram must be greater than zero")
	}

	price, err := s.activePrice(ctx)
	if err != nil {
		return entity.Transaction{}, err
	}

	// gram units / GramScale produces whole rupiah using the active buyback price.
	amount, err := mulDivRound(command.Gram.Units(), price.BuybackPrice, valueobject.GramScale)
	if err != nil || amount <= 0 {
		return entity.Transaction{}, apperror.New(
			apperror.CodeInvalidGram,
			"gram is too small or too large for the active buyback price",
		)
	}
	transaction := entity.Transaction{
		UserID: command.UserID, Type: valueobject.TransactionTypeSell,
		Amount: amount, Gram: command.Gram, UnitPrice: price.BuybackPrice,
	}

	// Balance verification and ledger insertion must share one database
	// transaction. The PostgreSQL adapter uses an advisory lock to serialize
	// concurrent sales for the same user and prevent overselling.
	err = s.uow.WithinTransaction(ctx, func(repository outbound.TransactionRepository) error {
		balance, err := repository.GetBalance(ctx, command.UserID, true)
		if err != nil {
			return err
		}
		if balance.LessThan(command.Gram) {
			return apperror.New(apperror.CodeInsufficientBalance, "insufficient gold balance")
		}
		return repository.Create(ctx, &transaction)
	})
	if err != nil {
		if isAppCode(err, apperror.CodeInsufficientBalance) {
			return entity.Transaction{}, err
		}
		return entity.Transaction{}, apperror.Wrap(apperror.CodeInternal, "failed to store sell transaction", err)
	}

	s.logger.Info(ctx, "gold sale completed", map[string]any{
		"user_id": command.UserID, "transaction_id": transaction.ID,
		"amount": amount, "gram": command.Gram.String(),
	})
	return transaction, nil
}

// ListByUser returns one user's paginated transaction ledger.
func (s *TransactionService) ListByUser(ctx context.Context, userID int64, page, limit int) (inbound.TransactionList, error) {
	page, limit = normalizePagination(page, limit)
	items, total, err := s.transactions.ListByUser(ctx, userID, page, limit)
	if err != nil {
		return inbound.TransactionList{}, apperror.Wrap(apperror.CodeInternal, "failed to retrieve transactions", err)
	}
	return listResult(items, total, page, limit), nil
}

// ListAll returns the administrator-facing paginated ledger across all users.
func (s *TransactionService) ListAll(ctx context.Context, page, limit int) (inbound.TransactionList, error) {
	page, limit = normalizePagination(page, limit)
	items, total, err := s.transactions.ListAll(ctx, page, limit)
	if err != nil {
		return inbound.TransactionList{}, apperror.Wrap(apperror.CodeInternal, "failed to retrieve transactions", err)
	}
	return listResult(items, total, page, limit), nil
}

// activePrice returns the current internal price and translates persistence
// errors into stable application-level price errors.
func (s *TransactionService) activePrice(ctx context.Context) (entity.GoldPrice, error) {
	price, err := s.prices.GetActive(ctx)
	if err != nil {
		if isAppCode(err, apperror.CodeNotFound) {
			return entity.GoldPrice{}, apperror.New(apperror.CodePriceNotConfigured, "gold price is not configured")
		}
		return entity.GoldPrice{}, apperror.Wrap(apperror.CodeInternal, "failed to retrieve gold price", err)
	}
	return price, nil
}

// normalizePagination applies safe defaults and caps the requested page size.
func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > maxPageSize {
		limit = maxPageSize
	}
	return page, limit
}

// listResult combines repository rows and counts into transport-independent
// pagination metadata.
func listResult(items []entity.Transaction, total int64, page, limit int) inbound.TransactionList {
	pages := int(total / int64(limit))
	if total%int64(limit) != 0 {
		pages++
	}
	return inbound.TransactionList{
		Items: items,
		Pagination: inbound.Pagination{
			Page: page, Limit: limit, Total: total, TotalPages: pages,
		},
	}
}

// mulDivRound computes (a*b)/divisor using half-up rounding and arbitrary-
// precision intermediates so valid int64 inputs cannot overflow silently.
func mulDivRound(a, b, divisor int64) (int64, error) {
	if a < 0 || b < 0 || divisor <= 0 {
		return 0, apperror.New(apperror.CodeValidation, "invalid fixed-point operands")
	}

	numerator := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(numerator, big.NewInt(divisor), remainder)

	// Half-up rounding increments the quotient when 2*remainder >= divisor.
	twiceRemainder := new(big.Int).Lsh(remainder, 1)
	if twiceRemainder.Cmp(big.NewInt(divisor)) >= 0 {
		quotient.Add(quotient, big.NewInt(1))
	}
	if !quotient.IsInt64() {
		return 0, apperror.New(apperror.CodeValidation, "calculation overflow")
	}
	return quotient.Int64(), nil
}
