package service

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/akylbek/payment-system/ledger-service/internal/interfaces"
	"github.com/akylbek/payment-system/ledger-service/internal/models"
	"github.com/akylbek/payment-system/ledger-service/internal/telemetry"
)

type LedgerService struct {
	repo interfaces.LedgerRepository
}

func NewLedgerService(repo interfaces.LedgerRepository) *LedgerService {
	return &LedgerService{repo: repo}
}

func (s *LedgerService) ConsumePaymentStateChanges(kafkaBrokers string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{kafkaBrokers},
		Topic:    "payment.state.changed",
		GroupID:  "ledger-service",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})
	defer reader.Close()

	ctx := context.Background()

	telemetry.Logger.Info("Started consuming payment.state.changed events")

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			telemetry.Logger.Error("Error reading message from Kafka", zap.Error(err))
			continue
		}

		var event models.PaymentStateChangedEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			telemetry.Logger.Error("Error unmarshaling event", zap.Error(err))
			continue
		}

		// Only process SUCCEEDED state
		if event.State == "SUCCEEDED" {
			telemetry.Logger.Info("Processing ledger entry",
				zap.String("payment_id", event.PaymentID),
				zap.String("state", event.State),
			)
			if err := s.recordPaymentSuccess(ctx, &event); err != nil {
				telemetry.Logger.Error("Error recording payment success",
					zap.String("payment_id", event.PaymentID),
					zap.Error(err),
				)
			}
		}
	}
}

func (s *LedgerService) recordPaymentSuccess(ctx context.Context, event *models.PaymentStateChangedEvent) error {
	merchantAccount := "merchant-" + event.PaymentID[:8]
	platformAccount := "platform-001"

	// Ensure merchant account exists
	if err := s.repo.EnsureAccount(ctx, merchantAccount, "merchant"); err != nil {
		return err
	}

	// Mock payment amount (in real system, this would come from payment data)
	amount := decimal.NewFromFloat(100.00)
	platformFee := decimal.NewFromFloat(2.00)
	merchantAmount := amount.Sub(platformFee)

	idempotencyKey := event.PaymentID + "-" + event.State

	// Record double-entry bookkeeping
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Credit merchant account
	if err := s.repo.RecordEntry(tx, merchantAccount, event.PaymentID, "credit", merchantAmount, idempotencyKey+"-merchant"); err != nil {
		return err
	}

	// Credit platform account (fee)
	if err := s.repo.RecordEntry(tx, platformAccount, event.PaymentID, "credit", platformFee, idempotencyKey+"-platform"); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	telemetry.Logger.Info("Recorded ledger entries",
		zap.String("payment_id", event.PaymentID),
		zap.String("merchant_amount", merchantAmount.String()),
		zap.String("platform_fee", platformFee.String()),
	)

	return nil
}
