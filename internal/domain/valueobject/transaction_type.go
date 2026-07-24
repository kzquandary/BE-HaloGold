package valueobject

// TransactionType identifies whether a ledger entry increases or decreases a
// user's gold balance.
type TransactionType string

const (
	// TransactionTypeBuy increases the user's gold balance.
	TransactionTypeBuy TransactionType = "BUY"
	// TransactionTypeSell decreases the user's gold balance.
	TransactionTypeSell TransactionType = "SELL"
)

// IsValid reports whether the transaction type is supported by the ledger.
func (t TransactionType) IsValid() bool {
	return t == TransactionTypeBuy || t == TransactionTypeSell
}
