package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type PaymentStateChangedEvent struct {
	PaymentID     string    `json:"payment_id"`
	State         string    `json:"state"`
	PreviousState string    `json:"previous_state"`
	Timestamp     time.Time `json:"timestamp"`
}

type LedgerEntry struct {
	ID        int64           `json:"id"`
	AccountID string          `json:"account_id"`
	PaymentID string          `json:"payment_id"`
	Type      string          `json:"type"` // debit or credit
	Amount    decimal.Decimal `json:"amount"`
	Balance   decimal.Decimal `json:"balance"`
	CreatedAt time.Time       `json:"created_at"`
}

type Account struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"` // merchant, platform, customer
	Balance   decimal.Decimal `json:"balance"`
	CreatedAt time.Time       `json:"created_at"`
}
