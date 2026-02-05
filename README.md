# POS Gin API

A clean, modular Point of Sale API built with Go and Gin framework.

## Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── app/            # Application initialization
│   ├── config/         # Configuration management
│   ├── database/       # Database connection
│   ├── module/         # Business modules
│   │   └── transaction/
│   └── router/         # HTTP routing
└── pkg/                # Public packages
```

## Prerequisites

- Go 1.25+
- PostgreSQL 12+

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure your database
3. Install dependencies:
   ```bash
   go mod download
   ```

## Running the Application

```bash
# Run directly
make run

# Or build and run
make build
./bin/server
```

## API Endpoints

### Transactions

- `POST /api/v1/transactions` - Create a new transaction

Example request:
```json
{
  "code": "TRX001",
  "total": 150.50
}
```

## Development

```bash
# Format code
make fmt

# Run tests
make test

# Clean build artifacts
make clean
```

## Architecture

This project follows clean architecture principles with:

- **Modular design**: Each business domain is a self-contained module
- **Dependency injection**: Dependencies are injected through constructors
- **Separation of concerns**: Handler → Service → Repository layers
- **No circular dependencies**: Clear dependency flow
