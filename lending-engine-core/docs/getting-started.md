# Getting Started

This guide provides everything you need to clone, configure, build, and run the `lending-engine-core` service locally.

---

## 🛠️ Prerequisites

To build and run `lending-engine-core`, you need:
- **Go**: Version 1.22 or newer
- **Docker & Docker Compose**: For local PostgreSQL, Redis, and the application server
- **Make**: (Optional) For running shortcut scripts in the `Makefile`

---

## 🚀 Quick Start in 3 Steps

### Step 1: Start Infrastructure Dependencies

Run the following command to start local PostgreSQL and Redis instances:

```bash
docker-compose up -d postgres redis
```

### Step 2: Configure Environment Variables

The project uses `.env.yaml` at the root directory to store runtime configuration. Create/verify your `.env.yaml` matches the following structure:

```yaml
APP_NAME: "lending-engine-core-local"
APP_ENV: "development"
HTTP_PORT: 8080

DATABASE:
  DB_HOST: "localhost"
  DB_PORT: 5432
  DB_USER: "postgres"
  DB_PASSWORD: "password"
  DB_NAME: "crediq"

RABBITMQ:
  URL: "amqp://guest:guest@localhost:5672/"
```

### Step 3: Run the Application

You can boot the application server directly using Go:

```bash
go run cmd/http/main.go
```

Alternatively, if you have `make` installed:
```bash
make run
```

---

## 🧪 Running Tests

To verify that the implementation works correctly, you can execute the test suite:

```bash
# Run all unit tests
go test ./...

# Run tests with coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

---

## 📍 Key API Endpoints

Once the server is running on port `8080`, you can access:
- **Health Check**: `GET http://localhost:8080/health`
- **Swagger UI API Specs**: `GET http://localhost:8080/swagger/index.html`
- **Scalar Documentation API Reference**: `GET http://localhost:8080/scalar`
- **Core Engine API Paths**:
  - `POST /api/v1/credit-accounts` (Create account)
  - `POST /api/v1/credit-accounts/{id}/disburse` (Disburse loan)
  - `POST /api/v1/credit-accounts/{id}/payments` (Record payment)
  - `POST /api/v1/payments/{id}/reverse` (Reverse payment)
  - `POST /api/v1/eod/calculate` (Trigger manual EOD batch)
