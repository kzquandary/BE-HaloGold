package dto

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/halogold/halogold-backend/internal/domain/entity"
	"github.com/halogold/halogold-backend/internal/domain/valueobject"
)

// TestMapTransactionPreservesFourDecimalGramPrecision verifies the documented behavior and guards against regression.
func TestMapTransactionPreservesFourDecimalGramPrecision(t *testing.T) {
	transaction := entity.Transaction{
		ID:        1,
		UserID:    2,
		Type:      valueobject.TransactionTypeBuy,
		Amount:    500_000,
		Gram:      valueobject.NewGramFromUnits(2571),
		UnitPrice: 1_945_200,
		CreatedAt: time.Unix(0, 0).UTC(),
	}

	payload, err := json.Marshal(MapTransaction(transaction))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"gram":0.2571`) {
		t.Fatalf("gram was not serialized exactly: %s", payload)
	}
}
