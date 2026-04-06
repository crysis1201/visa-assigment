# Transactions Routine API

A REST API for managing cardholder accounts and financial transactions.

## Tech Stack

- **Go** with [Gin](https://github.com/gin-gonic/gin) web framework
- **SQLite** for persistence (zero external dependencies)
- **Docker** for containerized deployment

## Quick Start

### Using the run script (recommended)

```bash
./run
```

This will auto-detect Docker or Go and start the application on port `8080`.

### Using Docker Compose

```bash
docker compose up --build
```

### Using Go directly

```bash
CGO_ENABLED=1 go run ./cmd/main.go
```

## Running Tests

```bash
CGO_ENABLED=1 go test ./... -v
```

## API Endpoints

### Create Account

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}'
```

**Response** `201 Created`:
```json
{"account_id": 1, "document_number": "12345678900"}
```

### Get Account

```bash
curl http://localhost:8080/accounts/1
```

**Response** `200 OK`:
```json
{"account_id": 1, "document_number": "12345678900"}
```

### Create Transaction

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "operation_type_id": 1, "amount": 50.0}'
```

**Response** `201 Created`:
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 1,
  "amount": -50.0,
  "event_date": "2020-01-01T10:32:07Z"
}
```

## Operation Types

| ID | Description | Amount Sign |
|----|------------|-------------|
| 1  | Normal Purchase | Negative |
| 2  | Purchase with installments | Negative |
| 3  | Withdrawal | Negative |
| 4  | Credit Voucher | Positive |

Purchases and withdrawals are automatically stored with negative amounts. Credit vouchers are stored with positive amounts.

## Project Structure

```
├── cmd/main.go                    # Application entrypoint
├── internal/
│   ├── model/model.go             # Domain models
│   ├── store/store.go             # Database layer (SQLite)
│   └── handler/
│       ├── handler.go             # HTTP handlers
│       └── handler_test.go        # Integration tests
├── Dockerfile                     # Multi-stage Docker build
├── docker-compose.yml             # Docker Compose config
├── run                            # Quick-start script
└── README.md
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server listen port |
| `DB_PATH` | `transactions.db` | SQLite database file path |
