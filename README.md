# Ledger Service

The Ledger Service is a microservice that maintains an immutable financial ledger of all payment transactions. It consumes payment state change events from Kafka and provides APIs for querying transaction history and balances.

## Overview

The Ledger Service is responsible for:
- Recording all payment state transitions in an immutable ledger
- Maintaining accurate financial records
- Providing transaction history and audit trails
- Supporting balance calculations and reconciliation
- Event-driven updates via Kafka
- Double-entry bookkeeping principles

## Architecture

```
Kafka (payment.state.changed) → Ledger Service → PostgreSQL (immutable ledger)
                                       ↓
                                REST APIs (queries)
```

## Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **Database**: PostgreSQL (append-only tables)
- **Message Broker**: Kafka (consumer)
- **Observability**: OpenTelemetry + Jaeger + Prometheus
- **Logging**: Zap (Uber)

## Configuration

The service uses environment variables for configuration:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8084` |
| `DATABASE_URL` | PostgreSQL connection string | Required |
| `KAFKA_BROKERS` | Kafka broker addresses | Required |
| `JAEGER_ENDPOINT` | Jaeger collector endpoint | Optional |

## API Endpoints

### Get Ledger Entries by Payment ID
```http
GET /api/v1/ledger/payment/:payment_id
```

**Response**: `200 OK`
```json
{
  "payment_id": "payment-uuid",
  "entries": [
    {
      "id": 1,
      "payment_id": "payment-uuid",
      "event_type": "PAYMENT_CREATED",
      "amount": 100.50,
      "currency": "USD",
      "debit_account": "customer-123",
      "credit_account": "merchant-456",
      "status": "NEW",
      "created_at": "2026-02-13T10:00:00Z"
    },
    {
      "id": 2,
      "payment_id": "payment-uuid",
      "event_type": "PAYMENT_APPROVED",
      "amount": 100.50,
      "currency": "USD",
      "debit_account": "customer-123",
      "credit_account": "merchant-456",
      "status": "APPROVED",
      "created_at": "2026-02-13T10:00:05Z"
    }
  ]
}
```

### Get Account Balance
```http
GET /api/v1/ledger/balance/:account_id
```

**Response**: `200 OK`
```json
{
  "account_id": "customer-123",
  "balance": -1500.75,
  "currency": "USD",
  "as_of": "2026-02-13T10:00:00Z"
}
```

### Get Transaction History
```http
GET /api/v1/ledger/history/:account_id?limit=50&offset=0
```

**Response**: `200 OK`
```json
{
  "account_id": "customer-123",
  "transactions": [
    {
      "id": 100,
      "payment_id": "payment-uuid",
      "amount": -100.50,
      "currency": "USD",
      "description": "PAYMENT_APPROVED",
      "balance_after": -1500.75,
      "created_at": "2026-02-13T10:00:00Z"
    }
  ],
  "total_count": 150,
  "limit": 50,
  "offset": 0
}
```

### Health Check
```http
GET /health
```

**Response**: `200 OK`
```json
{
  "status": "ok",
  "service": "ledger-service"
}
```

### Prometheus Metrics
```http
GET /metrics
```

## Kafka Event Consumption

### Subscribe to: `payment.state.changed`

The service consumes payment state change events from Kafka.

**Event Message Format**:
```json
{
  "payment_id": "payment-uuid",
  "previous_state": "NEW",
  "current_state": "APPROVED",
  "amount": 100.50,
  "currency": "USD",
  "customer_id": "customer-123",
  "merchant_id": "merchant-456",
  "changed_at": "2026-02-13T10:00:00Z",
  "reason": "Fraud check passed"
}
```

**Consumer Configuration**:
- Consumer Group: `ledger-service-group`
- Auto-commit: Disabled (manual commit after successful processing)
- Offset strategy: Earliest (for replay capability)

## Ledger Design

### Double-Entry Bookkeeping

Every transaction creates two entries:
1. **Debit**: Money leaving an account (customer)
2. **Credit**: Money entering an account (merchant)

```
Customer Account:  -$100 (Debit)
Merchant Account:  +$100 (Credit)
```

### Immutability

- Ledger entries are **never updated or deleted**
- All changes are recorded as new entries
- Complete audit trail maintained
- Point-in-time balance reconstruction possible

### Event Types

The ledger records these event types:
- `PAYMENT_CREATED`: Initial payment creation
- `PAYMENT_APPROVED`: Fraud check passed
- `PAYMENT_REJECTED`: Fraud check failed
- `PAYMENT_PROCESSING`: Payment being processed
- `PAYMENT_COMPLETED`: Payment successfully completed
- `PAYMENT_FAILED`: Payment processing failed
- `PAYMENT_REFUNDED`: Payment refunded

## Database Schema

### Ledger Entries Table
```sql
CREATE TABLE ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    payment_id VARCHAR(255) NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    amount DECIMAL(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    debit_account VARCHAR(255) NOT NULL,
    credit_account VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    -- Indexes for performance
    INDEX idx_payment_id (payment_id),
    INDEX idx_debit_account (debit_account),
    INDEX idx_credit_account (credit_account),
    INDEX idx_created_at (created_at DESC)
);

-- Ensure immutability
-- No UPDATE or DELETE permissions granted to application user
```

### Account Balances (Materialized View)
```sql
CREATE MATERIALIZED VIEW account_balances AS
SELECT 
    account_id,
    currency,
    SUM(amount) as balance,
    MAX(created_at) as last_updated
FROM (
    SELECT debit_account as account_id, -amount as amount, currency, created_at
    FROM ledger_entries
    UNION ALL
    SELECT credit_account as account_id, amount as amount, currency, created_at
    FROM ledger_entries
) combined
GROUP BY account_id, currency;

-- Refresh periodically or on-demand
CREATE INDEX idx_account_balances ON account_balances(account_id);
```

## Key Features

### Event Sourcing
- Complete history of all state changes
- Ability to replay events
- Temporal queries (balance at any point in time)
- Audit trail for compliance

### Idempotency
- Duplicate event detection using payment_id + event_type
- Safe to replay Kafka messages
- At-least-once delivery guaranteed

### Consistency
- ACID transactions for ledger entries
- Balance consistency maintained
- Referential integrity enforced

### Performance Optimization
- Database connection pooling
- Batch processing of Kafka messages
- Indexed queries for fast lookups
- Materialized views for balance calculations

## Running the Service

### Local Development

1. Set up environment variables:
```bash
export DATABASE_URL="postgresql://user:password@localhost:5432/ledger_service?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
export PORT="8084"
```

2. Run database migrations:
```bash
# Apply migrations from migrations/ directory
```

3. Start the service:
```bash
go run cmd/main.go
```

### Docker

Build and run with Docker:
```bash
docker build -t ledger-service .
docker run -p 8084:8084 \
  -e DATABASE_URL="..." \
  -e KAFKA_BROKERS="..." \
  ledger-service
```

### Docker Compose

Run as part of the complete system:
```bash
docker-compose up ledger-service
```

## Dependencies

### External Services
- **PostgreSQL**: Immutable ledger storage
- **Kafka**: Payment state change events
- **Jaeger** (optional): Distributed tracing

### Upstream Producers
- **Payment Orchestrator**: Publishes `payment.state.changed` events

### Downstream Consumers
- **Analytics Services**: Can query ledger data
- **Reconciliation Services**: Use ledger for settlement

## Monitoring

### Prometheus Metrics

Custom metrics exposed:
```
# Ledger metrics
ledger_entries_created_total{event_type}
ledger_processing_duration_seconds
ledger_kafka_lag_seconds
ledger_balance_calculations_total

# Kafka consumer metrics
kafka_messages_consumed_total
kafka_consumer_errors_total
kafka_commit_duration_seconds
```

### Key Alerts

Recommended alerts:
```yaml
# High Kafka lag
- alert: LedgerKafkaLag
  expr: kafka_consumer_lag{service="ledger"} > 1000
  
# Failed entry creation
- alert: LedgerEntryCreationFailed
  expr: rate(ledger_entry_errors_total[5m]) > 0.01

# Service down
- alert: LedgerServiceDown
  expr: up{job="ledger-service"} == 0
```

## Development

### Project Structure
```
ledger-service/
├── cmd/
│   └── main.go                  # Application entry point
├── internal/
│   ├── api/
│   │   └── router.go            # HTTP router setup
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── handlers/
│   │   └── ledger_handler.go    # HTTP handlers
│   ├── interfaces/
│   │   └── ledger_repository.go # Repository interface
│   ├── models/
│   │   └── ledger.go            # Domain models
│   ├── repository/
│   │   └── ledger_repository.go # Data access layer
│   ├── service/
│   │   └── ledger.go            # Business logic & Kafka consumer
│   └── telemetry/
│       └── telemetry.go         # Observability setup
├── migrations/
│   └── 001_ledger_service_schema.sql
├── Dockerfile
└── README.md
```

### Running Tests
```bash
go test ./...
```

## Reconciliation

### Daily Reconciliation
```sql
-- Verify double-entry integrity
SELECT 
    DATE(created_at) as date,
    currency,
    SUM(CASE WHEN amount > 0 THEN amount ELSE 0 END) as total_credits,
    SUM(CASE WHEN amount < 0 THEN ABS(amount) ELSE 0 END) as total_debits
FROM ledger_entries
GROUP BY DATE(created_at), currency;

-- Should always be: total_credits = total_debits
```

### Balance Verification
```sql
-- Recalculate balance for an account
SELECT 
    account_id,
    SUM(amount) as calculated_balance
FROM (
    SELECT debit_account as account_id, -amount as amount
    FROM ledger_entries
    WHERE debit_account = 'customer-123'
    UNION ALL
    SELECT credit_account as account_id, amount as amount
    FROM ledger_entries
    WHERE credit_account = 'customer-123'
) combined
GROUP BY account_id;
```

## Security Considerations

- Read-only database user for query endpoints
- Write permissions only for Kafka consumer
- No DELETE or UPDATE operations allowed on ledger
- Audit logs for all access
- Encrypted connections to database
- Rate limiting on query APIs

## Compliance

The ledger service supports:
- **PCI-DSS**: Immutable audit trail
- **SOX**: Financial record retention
- **GDPR**: Transaction history for data subjects
- **Audit Requirements**: Complete state change history

## Performance Considerations

### Database Optimization
- Partitioning by date for large tables
- Index on frequently queried columns
- Connection pooling (min: 10, max: 100)
- Query timeout: 30 seconds

### Kafka Consumer Tuning
```go
kafka.ReaderConfig{
    Brokers:        cfg.KafkaBrokers,
    Topic:          "payment.state.changed",
    GroupID:        "ledger-service-group",
    MinBytes:       1024,        // 1KB
    MaxBytes:       10485760,    // 10MB
    CommitInterval: time.Second,
    MaxWait:        time.Second,
}
```

## Disaster Recovery

### Backup Strategy
- Daily PostgreSQL backups
- Point-in-time recovery enabled
- Kafka offset tracking
- Ability to rebuild from Kafka if needed

### Recovery Procedure
1. Restore database from backup
2. Reset Kafka consumer offset to last committed
3. Replay messages from Kafka
4. Verify data integrity
5. Resume normal operation

## Graceful Shutdown

The service supports graceful shutdown:
- Stops consuming from Kafka
- Completes in-flight ledger writes
- Commits Kafka offsets
- Closes database connections
- Flushes metrics and traces
- 5-second timeout

## License

Copyright © 2026
