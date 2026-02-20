# Distributed Payment Service

A production-style distributed payment processing service built with Go, RabbitMQ, Redis, and PostgreSQL.

---

## Architecture Overview

This service simulates a payment processing flow:
1. API receives payment request
2. Idempotency key validated via Redis
3. Payment stored in PostgreSQL
4. Event published to RabbitMQ
5. Worker consumes and processes asynchronously

Tech stack:
- Go (Golang)
- PostgreSQL
- Redis
- RabbitMQ
- Docker Compose

---

## Features

- REST API for payment creation
- Idempotency handling using Redis (SETNX pattern)
- Asynchronous processing via RabbitMQ
- Durable queue & persistent messages
- Publisher confirmation
- Graceful shutdown
- Structured logging
- Dockerized local environment

---

## Run Locally

### 1 Start Dependencies

docker compose up -d

### 2 Run Application

go run cmd/api/main.go

### 3 Create Payment Request

curl -X POST http://localhost:8080/payments \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: abc-123" \
  -d '{
    "amount": 100000,
    "currency": "IDR",
    "user_id": "user-1"
  }'


## Author
Kevin Aprilio Turnip