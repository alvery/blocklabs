**Critical**: Both entry (`net_profit`) and exit (`profit_unreachable`, `target_reached`) rules read from the same `FundingForecastCache` — entry and exit funding data are always synchronized.

## Directory Structure

```
/
├── cmd/                    # Service entry points (main.go, wire.go, wire_gen.go, sets.go)
├── internal/               # Internal business logic (mirrors cmd/ structure)
│   ├── {service}/
│   │   ├── controller/grpc/   # gRPC handlers
│   │   ├── usecase/           # Business logic + interfaces
│   │   ├── storage/postgres/  # Data access
│   │   ├── entity/            # Domain models
│   │   └── jobs/              # Background jobs
├── config/                 # Service configuration structs
├── migrations/             # Atlas SQL migrations (per-service)
├── proto/                  # Protocol Buffer definitions
│   └── microspread/
│       ├── public/         # Client-facing APIs (HTTP gateway exposed)
│       ├── private/        # Internal cross-service APIs (gRPC only)
│       ├── common/         # Shared types
│       └── errors/         # Standardized errors
├── pkg/                    # Shared libraries
│   ├── slots/              # Orderbooks instance slot manager
│   └── ...                 # grpcserver, grpcclient, redis, logging, etc.
├── protogen/               # Generated proto code (DO NOT EDIT)
└── mocks/                  # Generated mocks (DO NOT EDIT)
```

## Development Patterns

### Layer Responsibilities

- **controller/grpc/**: Input validation, response formatting, no business logic
- **usecase/**: Business logic, orchestration, cross-service calls, event publishing
- **storage/postgres/**: Data access only, returns `pkg/errs` errors
- **entity/**: Domain models, request/response types
- **jobs/**: Background scheduled tasks (implement `jobs.Job` interface)

### Dependency Injection (Wire)

- `cmd/{service}/wire.go` — defines injectors
- `cmd/{service}/sets.go` — provider sets for composition
- `cmd/{service}/wire_gen.go` — generated (NEVER manually edit)

Run after changing providers: `cd cmd/{service} && ~/go/bin/wire`
