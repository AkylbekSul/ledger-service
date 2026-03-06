FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY services/ledger-service/ /app/services/ledger-service/

WORKDIR /app/services/ledger-service

RUN go mod download && go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o ledger-service ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/services/ledger-service/ledger-service .

EXPOSE 8084

CMD ["./ledger-service"]
