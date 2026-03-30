# Ledger Service

The Ledger Service is a microservice that maintains an immutable financial ledger of all payment transactions. It consumes payment state change events from Kafka and provides APIs for querying transaction history and account balances.

## Overview

The Ledger Service is responsible for:
- Recording all payment state transitions in an immutable, append-only ledger
- Maintaining accurate financial records using double-entry bookkeeping
- Providing transaction history and audit trails
- Supporting balance calculations and reconciliation
- Event-driven updates via Kafka
- Platform fee calculation on successful payments

## Architecture

```
Kafka (payment.state.changed) → Ledger Service → PostgreSQL (immutable ledger)
                                       ↓
                                REST APIs (queries)
```

## Technology Stack

- **Language**: Go 1.21
- **Web Framework**: Gin
- **Database**: PostgreSQL (append-only tables)
- **Message Broker**: Kafka (consumer via segmentio/kafka-go)
- **Observability**: OpenTelemetry + Jaeger (OTLP HTTP) + Prometheus
- **Logging**: Zap (Uber)
- **Decimal Precision**: shopspring/decimal

## Configuration

The service uses environment variables for configuration:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | HTTP server port | `8084` |
| `DATABASE_URL` | PostgreSQL connection string | Required |
| `KAFKA_BROKERS` | Comma-separated Kafka broker addresses | Required |
| `JAEGER_ENDPOINT` | Jaeger OTLP HTTP collector endpoint | `jaeger:4318` |

## API Endpoints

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

### Get Account Balance
```http
GET /accounts/:id/balance
```

Returns account details including the current balance.

**Response**: `200 OK`
```json
{
  "id": "merchant-abc12345",
  "type": "merchant",
  "balance": "98.00",
  "created_at": "2026-02-13T10:00:00Z"
}
```

### Get Account Ledger Entries
```http
GET /accounts/:id/entries
```

Returns the most recent 100 ledger entries for an account, ordered by creation date descending.

**Response**: `200 OK`
```json
[
  {
    "id": 1,
    "account_id": "merchant-abc12345",
    "payment_id": "payment-uuid",
    "type": "credit",
    "amount": "98.00",
    "balance": "98.00",
    "created_at": "2026-02-13T10:00:05Z"
  }
]
```

### Get Payment Ledger Entries
```http
GET /payments/:id/entries
```

Returns all ledger entries associated with a payment, ordered by creation date ascending.

**Response**: `200 OK`
```json
[
  {
    "id": 1,
    "account_id": "merchant-abc12345",
    "payment_id": "payment-uuid",
    "type": "credit",
    "amount": "98.00",
    "balance": "98.00",
    "created_at": "2026-02-13T10:00:05Z"
  },
  {
    "id": 2,
    "account_id": "platform-001",
    "payment_id": "payment-uuid",
    "type": "credit",
    "amount": "2.00",
    "balance": "2.00",
    "created_at": "2026-02-13T10:00:05Z"
  }
]
```

## Kafka Event Consumption

### Topic: `payment.state.changed`

The service consumes payment state change events from Kafka and processes only events where the state is `SUCCEEDED`.

**Event Message Format**:
```json
{
  "payment_id": "payment-uuid",
  "state": "SUCCEEDED",
  "previous_state": "PROCESSING",
  "timestamp": "2026-02-13T10:00:00Z"
}
```

**Consumer Configuration**:
- Consumer Group: `ledger-service`
- MinBytes: 10KB
- MaxBytes: 10MB
- Auto-commit: Disabled (manual handling)

### Payment Processing Logic

When a `SUCCEEDED` payment event is received:
1. Merchant account is created if it doesn't exist
2. Platform fee is calculated (fixed $2.00)
3. Two ledger entries are recorded in a single transaction:
   - **Merchant credit**: Payment amount minus platform fee
   - **Platform credit**: Platform fee amount
4. Account balances are updated atomically using row-level locks

## Database Schema

### Accounts Table
```sql
CREATE TABLE accounts (
    id VARCHAR(255) PRIMARY KEY,
    type VARCHAR(50) NOT NULL,         -- merchant, platform, customer
    entity_id VARCHAR(255),
    currency VARCHAR(3) DEFAULT 'USD',
    balance DECIMAL(20,2) DEFAULT 0,
    available_balance DECIMAL(20,2) DEFAULT 0,
    hold_balance DECIMAL(20,2) DEFAULT 0,
    status VARCHAR(50) DEFAULT 'active',
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Ledger Entries Table (Immutable)
```sql
CREATE TABLE ledger_entries (
    id BIGSERIAL PRIMARY KEY,
    account_id VARCHAR(255) NOT NULL REFERENCES accounts(id),
    payment_id VARCHAR(255) NOT NULL,
    entry_type VARCHAR(10) NOT NULL,   -- debit, credit
    amount DECIMAL(20,2) NOT NULL,
    balance DECIMAL(20,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    description TEXT,
    idempotency_key VARCHAR(255) UNIQUE,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- No UPDATE or DELETE permissions granted to application user
```

### Settlement Batches Table
```sql
CREATE TABLE settlement_batches (
    id VARCHAR(255) PRIMARY KEY,
    batch_number VARCHAR(255) UNIQUE NOT NULL,
    merchant_id VARCHAR(255) NOT NULL REFERENCES accounts(id),
    total_amount DECIMAL(20,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'USD',
    payment_count INT DEFAULT 0,
    status VARCHAR(50) DEFAULT 'pending',
    period_start TIMESTAMP,
    period_end TIMESTAMP,
    settled_at TIMESTAMP,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Transactions Table (Audit Log)
```sql
CREATE TABLE transactions (
    id VARCHAR(255) PRIMARY KEY,
    payment_id VARCHAR(255),
    customer_id VARCHAR(255),
    merchant_id VARCHAR(255),
    transaction_type VARCHAR(50),
    amount DECIMAL(20,2),
    currency VARCHAR(3) DEFAULT 'USD',
    status VARCHAR(50),
    balance_before DECIMAL(20,2),
    balance_after DECIMAL(20,2),
    description TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Key Features

### Double-Entry Bookkeeping

Every successful payment creates balanced entries:
```
Merchant Account:  +$98.00 (Credit - payment minus fee)
Platform Account:  +$2.00  (Credit - platform fee)
```

### Immutability

- Ledger entries are **never updated or deleted**
- All changes are recorded as new entries
- Complete audit trail maintained
- Point-in-time balance reconstruction possible

### Idempotency

- Duplicate event detection using unique `idempotency_key` per entry
- Safe to replay Kafka messages
- `ON CONFLICT DO NOTHING` ensures no duplicate entries

### Consistency

- ACID transactions with row-level locks (`SELECT ... FOR UPDATE`)
- Balance updates are atomic within the same transaction as entry creation
- Referential integrity enforced via foreign keys

## Project Structure
```
ledger-service/
├── cmd/
│   └── main.go                  # Application entry point & graceful shutdown
├── internal/
│   ├── api/
│   │   └── router.go            # HTTP router & middleware setup
│   ├── config/
│   │   └── config.go            # Environment-based configuration
│   ├── handlers/
│   │   └── ledger_handler.go    # HTTP request handlers
│   ├── interfaces/
│   │   └── ledger_repository.go # Repository interface contract
│   ├── models/
│   │   └── ledger.go            # Domain models (Account, LedgerEntry, Event)
│   ├── repository/
│   │   └── ledger_repository.go # PostgreSQL data access layer
│   ├── service/
│   │   └── ledger.go            # Business logic & Kafka consumer
│   └── telemetry/
│       └── telemetry.go         # Logging, tracing & metrics setup
├── migrations/
│   └── 001_ledger_service_schema.sql
├── Dockerfile
├── go.mod
└── README.md
```

## Running the Service

### Local Development

1. Set up environment variables:
```bash
export DATABASE_URL="postgresql://user:password@localhost:5432/ledger_service?sslmode=disable"
export KAFKA_BROKERS="localhost:9092"
export PORT="8084"
```

2. Start the service:
```bash
go run cmd/main.go
```

The service automatically initializes the database schema and creates a default platform account (`platform-001`) on startup.

### Docker

```bash
docker build -t ledger-service .
docker run -p 8084:8084 \
  -e DATABASE_URL="postgresql://user:password@host:5432/ledger_service?sslmode=disable" \
  -e KAFKA_BROKERS="kafka:9092" \
  ledger-service
```

### Docker Compose

```bash
docker-compose up ledger-service
```

## Dependencies

### External Services
- **PostgreSQL**: Immutable ledger storage
- **Kafka**: Payment state change events
- **Jaeger** (optional): Distributed tracing via OTLP HTTP

### Upstream Producers
- **Payment Orchestrator**: Publishes `payment.state.changed` events

## Observability

### Logging
- Structured JSON logging via Zap
- ISO8601 timestamp format
- Request logging middleware with method, path, status, client IP, and trace ID

### Distributed Tracing
- OpenTelemetry with OTLP HTTP exporter
- Trace context propagation from incoming requests
- Trace ID added to response headers (`X-Trace-ID`)
- 100% sampling rate

### Prometheus Metrics
- Exposed at `/metrics` endpoint
- Standard Go runtime and HTTP metrics

## Graceful Shutdown

The service handles `SIGINT` and `SIGTERM` signals:
1. Stops accepting new HTTP connections
2. Completes in-flight requests
3. Shuts down telemetry (flushes traces and logs)
4. 5-second timeout for pending operations

## Running Tests
```bash
go test ./...
```

## License

Copyright © 2026
