package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/akylbek/payment-system/ledger-service/internal/interfaces"
)

type LedgerHandler struct {
	repo interfaces.LedgerRepository
}

func NewLedgerHandler(repo interfaces.LedgerRepository) *LedgerHandler {
	return &LedgerHandler{repo: repo}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *LedgerHandler) GetAccountBalance(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("id")

	account, err := h.repo.GetAccountByID(r.Context(), accountID)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Account not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch account"})
		return
	}

	writeJSON(w, http.StatusOK, account)
}

func (h *LedgerHandler) GetAccountEntries(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("id")

	entries, err := h.repo.GetEntriesByAccount(r.Context(), accountID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch entries"})
		return
	}

	writeJSON(w, http.StatusOK, entries)
}

func (h *LedgerHandler) GetPaymentEntries(w http.ResponseWriter, r *http.Request) {
	paymentID := r.PathValue("id")

	entries, err := h.repo.GetEntriesByPayment(r.Context(), paymentID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to fetch entries"})
		return
	}

	writeJSON(w, http.StatusOK, entries)
}
