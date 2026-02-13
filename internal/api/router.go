package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/akylbek/payment-system/ledger-service/internal/handlers"
	"github.com/akylbek/payment-system/ledger-service/internal/interfaces"
	"github.com/akylbek/payment-system/ledger-service/internal/telemetry"
)

// SetupRouter configures and returns the Gin router with all ledger routes
func SetupRouter(ledgerRepo interfaces.LedgerRepository) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(telemetry.TracingMiddleware())

	// Prometheus metrics endpoint
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "ledger-service"})
	})

	// Initialize handlers
	ledgerHandler := handlers.NewLedgerHandler(ledgerRepo)

	// Account routes
	r.GET("/accounts/:id/balance", ledgerHandler.GetAccountBalance)
	r.GET("/accounts/:id/entries", ledgerHandler.GetAccountEntries)

	// Payment routes
	r.GET("/payments/:id/entries", ledgerHandler.GetPaymentEntries)

	return r
}
