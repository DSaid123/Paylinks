# paylinks

REST сервис для бухгалтерии с двойной записью, балансами по счёту, идемпотентностью и метриками.

## Эндпоинты
- POST /accounts
- GET /accounts/{id}/balance
- POST /transactions
- GET /transactions/{id}
- GET /healthz
- GET /metrics

## Запуск (Docker)
docker compose up --build

## Локально
export PG_DSN="postgres://ledger:ledger@localhost:5432/ledger?sslmode=disable"
export HTTP_ADDR=":8080"
GOWORK=off go mod tidy
go run ./cmd/ledgerd
