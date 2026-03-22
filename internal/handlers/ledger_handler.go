package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/akylbek/payment-system/ledger-service/internal/interfaces"
	"github.com/akylbek/payment-system/ledger-service/internal/telemetry"
)

type LedgerHandler struct {
	repo interfaces.LedgerRepository
}

func NewLedgerHandler(repo interfaces.LedgerRepository) *LedgerHandler {
	return &LedgerHandler{repo: repo}
}

func (h *LedgerHandler) GetAccountBalance(c *gin.Context) {
	accountID := c.Param("id")

	account, err := h.repo.GetAccountByID(c.Request.Context(), accountID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Account not found"})
		return
	}
	if err != nil {
		telemetry.Logger.Error("Failed to fetch account balance",
			zap.String("account_id", accountID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch account"})
		return
	}

	c.JSON(http.StatusOK, account)
}

func (h *LedgerHandler) GetAccountEntries(c *gin.Context) {
	accountID := c.Param("id")

	entries, err := h.repo.GetEntriesByAccount(c.Request.Context(), accountID)
	if err != nil {
		telemetry.Logger.Error("Failed to fetch account entries",
			zap.String("account_id", accountID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entries"})
		return
	}

	c.JSON(http.StatusOK, entries)
}

func (h *LedgerHandler) GetPaymentEntries(c *gin.Context) {
	paymentID := c.Param("id")

	entries, err := h.repo.GetEntriesByPayment(c.Request.Context(), paymentID)
	if err != nil {
		telemetry.Logger.Error("Failed to fetch payment entries",
			zap.String("payment_id", paymentID),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch entries"})
		return
	}

	c.JSON(http.StatusOK, entries)
}
