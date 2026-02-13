package interfaces

import (
	"context"
	"database/sql"

	"github.com/shopspring/decimal"

	"github.com/akylbek/payment-system/ledger-service/internal/models"
)

// LedgerRepository defines the contract for ledger data access
type LedgerRepository interface {
	EnsureAccount(ctx context.Context, accountID, accountType string) error
	BeginTx(ctx context.Context) (*sql.Tx, error)
	RecordEntry(tx *sql.Tx, accountID, paymentID, entryType string, amount decimal.Decimal, idempotencyKey string) error
	GetAccountByID(ctx context.Context, accountID string) (*models.Account, error)
	GetEntriesByAccount(ctx context.Context, accountID string) ([]models.LedgerEntry, error)
	GetEntriesByPayment(ctx context.Context, paymentID string) ([]models.LedgerEntry, error)
}
