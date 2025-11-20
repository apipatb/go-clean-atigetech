# Go Clean Architecture - Atigetech

A Clean Architecture implementation in Go with domain-driven design patterns.

## Project Structure

```
├── cmd/                      # Command-line applications
│   ├── api/                  # API server entry point
│   └── cli/                  # CLI tools
├── internal/                 # Private application code
│   ├── domain/               # Business logic and entities
│   ├── repository/           # Data persistence layer
│   ├── usecase/              # Business use cases/logic
│   └── interfaces/           # Interface adapters (HTTP, gRPC, etc.)
├── pkg/                      # Public library packages
│   ├── logger/               # Logging utilities
│   ├── middleware/           # HTTP/gRPC middleware
│   └── utils/                # General utilities
├── api/                      # API definitions
│   └── proto/                # Protocol buffer definitions
├── configs/                  # Configuration files
├── scripts/                  # Build and deployment scripts
├── tests/                    # Integration tests
├── docs/                     # Documentation
└── .github/workflows/        # CI/CD workflows
```

## Architecture Layers

- **Domain**: Business entities and interfaces
- **Use Case**: Application business rules
- **Repository**: Data access abstraction
- **Interfaces**: External interface adapters (REST API, gRPC, etc.)

## Getting Started

### Prerequisites

- Go 1.21+
- Make

### Installation

```bash
# Clone the repository
git clone https://github.com/apipatb/go-clean-atigetech.git
cd go-clean-atigetech

# Download dependencies
go mod download

# Build the application
make build

# Run the application
make run
```

## Available Commands

```bash
make build       # Build the application
make run         # Run the application
make test        # Run tests
make clean       # Clean build artifacts
make fmt         # Format code
make lint        # Run linter
make mod-tidy    # Tidy go.mod
```

## API Endpoints

- `GET /health` - Health check endpoint

## Contributing

1. Create a feature branch
2. Make your changes
3. Run tests and linter
4. Submit a pull request

## License

MIT
