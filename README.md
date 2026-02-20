# Product Catalog Service

A simplified Product Catalog Service built with Go, following Domain-Driven Design (DDD) and Clean Architecture principles. Uses Google Cloud Spanner for persistence and gRPC for transport.

## Architecture

### Layers

- **Domain Layer** (`internal/app/product/domain/`) — Pure business logic with no external dependencies. Contains the Product aggregate, value objects (Money, Discount), domain events, and domain errors.
- **Application Layer** (`internal/app/product/usecases/`, `queries/`) — Use cases (commands) and queries following CQRS. Commands go through domain aggregates; queries bypass domain for optimization.
- **Infrastructure Layer** (`internal/app/product/repo/`) — Spanner repository implementation. Repositories return mutations (never apply them).
- **Transport Layer** (`internal/transport/grpc/`) — Thin gRPC handlers that validate input, map to application requests, and call use cases.

### Key Patterns

- **Golden Mutation Pattern** — Every write operation: Load aggregate → Call domain method → Build commit plan → Apply atomically
- **CommitPlan** — Custom transaction management library (`commitplan/`) that collects mutations and applies them atomically via Spanner
- **Transactional Outbox** — Domain events stored in `outbox_events` table within the same transaction as business data
- **Change Tracking** — Repositories read dirty fields to build targeted updates (no full-row overwrites)
- **CQRS** — Strict separation between commands (through domain) and queries (direct read models)

### Design Decisions

1. **Domain purity**: The domain package imports only Go standard library (`time`, `math/big`, `crypto/rand`, `fmt`, `errors`). No `context.Context`, no database libraries.
2. **Money as `*big.Rat`**: Precise decimal arithmetic using Go's `math/big.Rat`. Stored as numerator/denominator in Spanner for lossless representation.
3. **ID generation**: UUIDs generated in domain using `crypto/rand` (standard library only) to maintain domain purity.
4. **Repository returns mutations**: `InsertMut`/`UpdateMut` return `*spanner.Mutation` — the use case builds the commit plan and applies it.
5. **Outbox events enriched in use cases**: Domain captures simple event intents; use cases add metadata before persisting.

## Prerequisites

- Go 1.21+
- Docker (for Spanner emulator)
- [buf](https://buf.build/) CLI (for proto generation)
- `gcloud` CLI (for Spanner instance/database creation)

## Setup

### 1. Start Spanner Emulator

```bash
docker-compose up -d
```

### 2. Set Emulator Environment

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
```

### 3. Run Migrations

```bash
make migrate
```

This creates the Spanner instance, database, and tables on the emulator.

### 4. Generate Proto Code

```bash
make generate
```

### 5. Tidy Dependencies

```bash
make tidy
```

## Running

### Run Tests

```bash
# Unit tests (domain layer, no emulator needed)
make test-unit

# E2E tests (requires running emulator)
make test-e2e

# All tests
make test
```

### Start the gRPC Server

```bash
make run
```

The server listens on port `50051` by default. Configure via `GRPC_PORT` environment variable.

## Project Structure

```
catalog-proj/
├── cmd/server/main.go                  # Service entry point
├── commitplan/                         # CommitPlan library (separate module)
│   ├── plan.go                         # Plan type for collecting mutations
│   ├── committer.go                    # Committer interface
│   └── drivers/spanner/committer.go    # Spanner implementation
├── internal/
│   ├── app/product/
│   │   ├── domain/                     # Pure domain layer
│   │   │   ├── product.go              # Product aggregate
│   │   │   ├── money.go                # Money value object
│   │   │   ├── discount.go             # Discount value object
│   │   │   ├── domain_events.go        # Domain events
│   │   │   ├── domain_errors.go        # Sentinel errors
│   │   │   └── services/               # Domain services
│   │   ├── usecases/                   # Command handlers (write)
│   │   ├── queries/                    # Query handlers (read)
│   │   ├── contracts/                  # Interfaces
│   │   └── repo/                       # Spanner implementation
│   ├── models/                         # DB model structs
│   ├── transport/grpc/                 # gRPC handlers
│   ├── services/options.go             # DI container
│   └── pkg/                            # Shared utilities
├── proto/product/v1/                   # Proto definitions
├── migrations/                         # Spanner DDL
├── tests/e2e/                          # E2E tests
├── docker-compose.yml                  # Spanner emulator
└── Makefile                            # Build commands
```

## API

The gRPC API exposes:

| RPC | Type | Description |
|-----|------|-------------|
| `CreateProduct` | Command | Create a new product |
| `UpdateProduct` | Command | Update product details |
| `ActivateProduct` | Command | Activate a product |
| `DeactivateProduct` | Command | Deactivate a product |
| `ApplyDiscount` | Command | Apply a percentage discount |
| `RemoveDiscount` | Command | Remove active discount |
| `GetProduct` | Query | Get product with effective price |
| `ListProducts` | Query | List active products with pagination |

Price format in proto: `"numerator/denominator"` (e.g., `"1999/100"` for $19.99).
