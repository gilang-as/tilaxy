# VM Node Agent

VM Node Agent is a Go service responsible for managing Firecracker microVMs on individual compute nodes within the Tilaxi Platform. It provides APIs for VM lifecycle management (create, start, stop, delete) and reports resource availability to the workspace-engine.

## Overview

The VM Node Agent runs on each compute node and:
- Manages Firecracker microVM processes
- Exposes HTTP APIs for VM lifecycle operations
- Reports node resource availability (CPU, memory) to workspace-engine
- Handles VM health monitoring and status reporting
- Validates resource requests before VM creation

## Architecture

```
vm-node-agent/
├── cmd/
│   └── api/
│       └── main.go           # Application entry point
├── handler/                  # HTTP handlers
├── usecase/                  # Business logic layer
├── repository/               # Data persistence layer
├── internal/
│   ├── config/              # Configuration management
│   └── log/                 # Logging utilities
├── pkg/
│   └── errors/              # Custom error types
├── app.go                   # Application initialization
├── go.mod                   # Go module definition
├── Makefile                # Build automation
└── README.md               # This file
```

## Prerequisites

- Go 1.21 or higher
- Firecracker (for VM management)
- Make (optional, for build automation)

## Getting Started

### Installation

1. Clone the repository:
```bash
git clone https://github.com/tilaxi/tilaxi.git
cd tilaxi/vm-node-agent
```

2. Install dependencies:
```bash
go mod download
```

### Building

Build the application using Make:
```bash
make build
```

Or using Go directly:
```bash
go build -o bin/vm-node-agent ./cmd/api
```

### Running

Run the application using Make:
```bash
make run
```

Or run the compiled binary:
```bash
./bin/vm-node-agent
```

## Development

### Project Structure

- **cmd/api/** - Main application entry point
- **handler/** - HTTP request handlers and routing
- **usecase/** - Business logic and orchestration
- **repository/** - Data access layer
- **internal/** - Internal packages (config, logging)
- **pkg/** - Public packages that can be imported by other services

### Available Make Commands

```bash
make help         # Show available commands
make build        # Build the application
make run          # Run the application
make test         # Run tests
make clean        # Remove build artifacts
make fmt          # Format code
make vet          # Run go vet
make lint         # Run golangci-lint
make tidy         # Tidy dependencies
```

### Testing

Run tests with coverage:
```bash
make test
```

### Code Quality

Format code:
```bash
make fmt
```

Run static analysis:
```bash
make vet
```

Run linter (requires golangci-lint):
```bash
make lint
```

## Configuration

The VM Node Agent uses environment variables for configuration. Copy `.env.example` to `.env` and customize for your environment:

```bash
cp .env.example .env
```

### Configuration Options

#### Server Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `SERVER_HOST` | No | `0.0.0.0` | HTTP server host address |
| `HTTP_PORT` | Yes | `8081` | HTTP server port (1-65535) |
| `SHUTDOWN_TIMEOUT_SECONDS` | No | `30` | Graceful shutdown timeout in seconds |

#### Firecracker Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `FIRECRACKER_BINARY_PATH` | No* | - | Path to Firecracker binary (e.g., `/usr/local/bin/firecracker`) |
| `FIRECRACKER_SOCKET_DIR` | No | `/tmp/firecracker-sockets` | Directory for Firecracker socket files |
| `MAX_VMS_PER_NODE` | Yes | `10` | Maximum number of VMs per node (must be > 0) |

*Note: `FIRECRACKER_BINARY_PATH` is required for VM operations. If not set, the agent will start but VM operations will not be available.

#### Logging Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `LOG_LEVEL` | Yes | `INFO` | Log level: `DEBUG`, `INFO`, `WARN`, or `ERROR` |
| `LOG_FORMAT` | No | `json` | Log format: `json` or `text` |

#### Integration Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `WORKSPACE_ENGINE_URL` | No | - | Workspace Engine API URL (e.g., `http://workspace-engine:8080`) |

### Configuration Validation

The application validates configuration at startup:
- Required fields must be set with valid values
- Port numbers must be in the range 1-65535
- Log level must be one of: DEBUG, INFO, WARN, ERROR
- MAX_VMS_PER_NODE must be greater than 0

If validation fails, the application will exit with a clear error message indicating which configuration is missing or invalid.

### Example Configuration

```bash
# Server
SERVER_HOST=0.0.0.0
HTTP_PORT=8081
SHUTDOWN_TIMEOUT_SECONDS=30

# Firecracker
FIRECRACKER_BINARY_PATH=/usr/local/bin/firecracker
FIRECRACKER_SOCKET_DIR=/tmp/firecracker-sockets
MAX_VMS_PER_NODE=20

# Logging
LOG_LEVEL=DEBUG
LOG_FORMAT=json

# Integration
WORKSPACE_ENGINE_URL=http://localhost:8080
```

## API Endpoints

API endpoints will be documented as they are implemented.

## Contributing

1. Follow Go best practices and project conventions
2. Write tests for new features
3. Run `make fmt` and `make vet` before committing
4. Update documentation as needed

## License

Part of the Tilaxi Platform.

---

*Tilaxi Platform — VM Node Agent Documentation*
