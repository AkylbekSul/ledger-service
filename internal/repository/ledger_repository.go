package repository

import (
	"context"
	"database/sql"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/akylbek/payment-system/ledger-service/internal/models"
	"github.com/akylbek/payment-system/ledger-service/internal/telemetry"
)

type LedgerRepository struct {
	db *sql.DB
}

func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) InitDB() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS accounts (
			id VARCHAR(255) PRIMARY KEY,
			type VARCHAR(50) NOT NULL,
			balance DECIMAL(20,2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_accounts_type ON accounts(type)`,

		`CREATE TABLE IF NOT EXISTS ledger_entries (
			id BIGSERIAL PRIMARY KEY,
			account_id VARCHAR(255) NOT NULL,
			payment_id VARCHAR(255) NOT NULL,
			entry_type VARCHAR(50) NOT NULL,
			amount DECIMAL(20,2) NOT NULL,
			balance DECIMAL(20,2) NOT NULL,
			idempotency_key VARCHAR(255) UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_entries_account_id ON ledger_entries(account_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_entries_payment_id ON ledger_entries(payment_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ledger_entries_idempotency_key ON ledger_entries(idempotency_key)`,
	}

	for _, query := range queries {
		if _, err := r.db.Exec(query); err != nil {
			return err
		}
	}

	// Create default platform account
	r.db.Exec(`
		INSERT INTO accounts (id, type, balance)
		VALUES ('platform-001', 'platform', 0)
		ON CONFLICT (id) DO NOTHING
	`)

	return nil
}

func (r *LedgerRepository) EnsureAccount(ctx context.Context, accountID, accountType string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO accounts (id, type, balance)
		VALUES ($1, $2, 0)
		ON CONFLICT (id) DO NOTHING
	`, accountID, accountType)
	return err
}

func (r *LedgerRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *LedgerRepository) RecordEntry(tx *sql.Tx, accountID, paymentID, entryType string, amount decimal.Decimal, idempotencyKey string) error {
	// Get current balance
	var balance decimal.Decimal
	err := tx.QueryRow(`
		SELECT balance FROM accounts WHERE id = $1 FOR UPDATE
	`, accountID).Scan(&balance)
	if err != nil {
		return err
	}

	// Calculate new balance
	var newBalance decimal.Decimal
	if entryType == "credit" {
		newBalance = balance.Add(amount)
	} else {
		newBalance = balance.Sub(amount)
	}

	// Insert ledger entry (idempotency check)
	_, err = tx.Exec(`
		INSERT INTO ledger_entries (account_id, payment_id, entry_type, amount, balance, idempotency_key)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (idempotency_key) DO NOTHING
	`, accountID, paymentID, entryType, amount, newBalance, idempotencyKey)
	if err != nil {
		return err
	}

	// Update account balance
	_, err = tx.Exec(`
		UPDATE accounts SET balance = $1, updated_at = NOW()
		WHERE id = $2
	`, newBalance, accountID)

	return err
}

func (r *LedgerRepository) GetAccountByID(ctx context.Context, accountID string) (*models.Account, error) {
	var account models.Account
	err := r.db.QueryRowContext(ctx, `
		SELECT id, type, balance, created_at
		FROM accounts WHERE id = $1
	`, accountID).Scan(&account.ID, &account.Type, &account.Balance, &account.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *LedgerRepository) GetEntriesByAccount(ctx context.Context, accountID string) ([]models.LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, payment_id, entry_type, amount, balance, created_at
		FROM ledger_entries
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT 100
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.LedgerEntry
	for rows.Next() {
		var entry models.LedgerEntry
		if err := rows.Scan(&entry.ID, &entry.AccountID, &entry.PaymentID,
			&entry.Type, &entry.Amount, &entry.Balance, &entry.CreatedAt); err != nil {
			telemetry.Logger.Error("Failed to scan account ledger entry",
				zap.String("account_id", accountID),
				zap.Error(err),
			)
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}

func (r *LedgerRepository) GetEntriesByPayment(ctx context.Context, paymentID string) ([]models.LedgerEntry, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, account_id, payment_id, entry_type, amount, balance, created_at
		FROM ledger_entries
		WHERE payment_id = $1
		ORDER BY created_at ASC
	`, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.LedgerEntry
	for rows.Next() {
		var entry models.LedgerEntry
		if err := rows.Scan(&entry.ID, &entry.AccountID, &entry.PaymentID,
			&entry.Type, &entry.Amount, &entry.Balance, &entry.CreatedAt); err != nil {
			telemetry.Logger.Error("Failed to scan payment ledger entry",
				zap.String("payment_id", paymentID),
				zap.Error(err),
			)
			continue
		}
		entries = append(entries, entry)
	}

	return entries, nil
}
