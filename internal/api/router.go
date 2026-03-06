package api

import (
	"encoding/json"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/akylbek/payment-system/ledger-service/internal/handlers"
	"github.com/akylbek/payment-system/ledger-service/internal/interfaces"
	"github.com/akylbek/payment-system/ledger-service/internal/telemetry"
)

// SetupRouter configures and returns the HTTP mux with all ledger routes
func SetupRouter(ledgerRepo interfaces.LedgerRepository) http.Handler {
	mux := http.NewServeMux()

	// Prometheus metrics endpoint
	mux.Handle("GET /metrics", promhttp.Handler())

	// Health check endpoint
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "ledger-service"})
	})

	// Initialize handlers
	ledgerHandler := handlers.NewLedgerHandler(ledgerRepo)

	// Account routes
	mux.HandleFunc("GET /accounts/{id}/balance", ledgerHandler.GetAccountBalance)
	mux.HandleFunc("GET /accounts/{id}/entries", ledgerHandler.GetAccountEntries)

	// Payment routes
	mux.HandleFunc("GET /payments/{id}/entries", ledgerHandler.GetPaymentEntries)

	// Apply global middleware
	var handler http.Handler = mux
	handler = telemetry.TracingMiddleware(handler)
	handler = telemetry.RecoveryMiddleware(handler)

	return handler
}
