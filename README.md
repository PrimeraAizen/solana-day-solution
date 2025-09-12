# 🚀 JitoFlow DEX Aggregator Backend

A MEV-resistant and high-reliability DEX aggregator built on the Solana blockchain, leveraging the Jito Labs Block Engine for private mempool inclusion and protection from front-running attacks.

## 🎯 Overview

JitoFlow addresses two primary pain points in DeFi:

1. **MEV Exploitation**: Protection from sandwich attacks and front-running by sophisticated bots
2. **Transaction Unreliability**: Higher execution probability during network congestion periods

Instead of broadcasting transactions to the public RPC pool, JitoFlow wraps user swap transactions into Jito Bundles and sends them directly to network validators through the Jito Block Engine.

## 🏗️ Architecture

The backend follows **Clean Architecture** principles with well-organized layers and centralized application management:

```
cmd/                    # Application entry points
├── server/            # Main server application

internal/               # Private application code
├── app/               # Application structure & lifecycle
├── config/            # Configuration management
├── delivery/          # Delivery layer (HTTP handlers)
│   └── http/         # HTTP transport
├── service/           # Service layer (business logic)
├── repository/        # Repository layer (external APIs)
└── models/           # Domain models and types

pkg/                   # Public packages (reusable)
```

### 🎯 Application Structure

The `internal/app` package provides centralized application management:

- **Dependency Injection**: Automatic initialization of all components
- **Lifecycle Management**: Graceful startup and shutdown
- **Health Checks**: Built-in application health monitoring
- **Configuration**: Centralized config loading and validation
- **Version Management**: Build-time metadata and version info

Key features:
- Clean separation of concerns
- Testable architecture
- Production-ready error handling
- Graceful shutdown with signal handling

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Framework**: Gin (HTTP router)
- **Solana Library**: github.com/gagliardetto/solana-go
- **External APIs**: Jupiter V6 API, Jito Block Engine
- **Deployment**: Docker, Docker Compose

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- Docker (optional)
- Solana CLI (for keypair generation)

### 1. Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd solana-mvp-back

# Set up development environment
make setup
```

### 2. Configure Environment

```bash
# Copy example environment file
cp env.example .env

# Generate a tip account keypair
make generate-keypair

# Edit .env file with your configuration
nano .env
```

**Important**: Set your `JITO_TIP_ACCOUNT_KEY` in the `.env` file:

```bash
# Generate keypair and get base64 encoded private key
solana-keygen new --no-bip39-passphrase --outfile tip-account.json
base64 < tip-account.json
```

### 3. Run the Application

#### Local Development
```bash
make run
```

#### Docker
```bash
make docker-compose-up
```

The server will start on `http://localhost:8080`

## 📡 API Endpoints

### Health Check
```http
GET /api/health
```

### Get Quote from Jupiter
```http
GET /api/quote?inputMint=So11111111111111111111111111111111111111112&outputMint=EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v&amount=1000000
```

### Get Swap Transaction
```http
POST /api/swap-transaction
Content-Type: application/json

{
  "quoteResponse": { /* Jupiter quote response */ },
  "userPublicKey": "..."
}
```

### Submit Bundle to Jito
```http
POST /api/submit_bundle
Content-Type: application/json

{
  "signedTransaction": "base64-encoded-signed-transaction"
}
```

## 🔧 Development

### Available Commands

```bash
make help           # Show all available commands
make setup          # Set up development environment
make run            # Run the application locally
make build          # Build the binary
make test           # Run tests
make lint           # Run linter
make fmt            # Format code
make check          # Run all checks
make docker-build   # Build Docker image
make docker-compose-up    # Start with docker-compose
make docker-compose-down  # Stop docker-compose services
```

### Code Quality

The project includes several code quality tools:

- **golangci-lint**: Comprehensive linting
- **go vet**: Static analysis
- **gosec**: Security scanning
- **gofmt**: Code formatting

Run all checks:
```bash
make check
```

## 🐳 Docker Deployment

### Build and Run with Docker

```bash
# Build Docker image
make docker-build

# Run with docker-compose
make docker-compose-up
```

### Production Deployment

1. **Build for production**:
   ```bash
   make deploy-build
   ```

2. **Configure environment variables** for production
3. **Deploy** using your preferred container orchestration platform

## ⚙️ Configuration

The application is configured through environment variables. See `env.example` for all available options.

### Key Configuration Areas

- **Server**: Host, port, timeouts
- **Jupiter API**: Base URL, timeouts, retry settings
- **Jito**: Block engine URL, tip account, tip amount
- **Solana**: RPC URL, commitment level
- **CORS**: Origins, headers, methods

## 🔐 Security

### Production Security Checklist

- [ ] Set `DEBUG=false` in production
- [ ] Use `APP_ENV=production`
- [ ] Configure proper CORS origins
- [ ] Secure the tip account private key
- [ ] Use HTTPS in production
- [ ] Implement rate limiting
- [ ] Set up monitoring and alerting
- [ ] Use secrets management for sensitive data

### Tip Account Security

The tip account private key is sensitive. In production:

1. Use environment variable injection from a secrets manager
2. Rotate keys regularly
3. Monitor account balance and transactions
4. Use minimal funding (only what's needed for tips)

## 📊 Monitoring

### Health Checks

The application provides health check endpoints for monitoring:

- `GET /api/health` - Overall health status

### Logging

Structured logging is implemented with configurable log levels:
- `debug`, `info`, `warn`, `error`

### Metrics

Add metrics collection for production monitoring:
- Request counts and latencies
- Error rates
- Jito bundle success rates
- Jupiter API response times

## 🧪 Testing

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# View coverage report
open coverage.html
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linting: `make check`
5. Submit a pull request

## 📚 API Documentation

### Jupiter Integration

The backend proxies requests to Jupiter V6 API for:
- Route discovery and optimization
- Swap transaction construction
- Price impact calculation

### Jito Integration

Jito integration includes:
- Bundle creation with user transaction + tip transaction
- Private mempool submission
- Bundle status tracking

## 🐛 Troubleshooting

### Common Issues

1. **"Tip account key invalid"**
   - Ensure your `JITO_TIP_ACCOUNT_KEY` is properly base64 encoded
   - Verify the keypair was generated correctly

2. **"Jupiter API timeout"**
   - Check your network connectivity
   - Increase `JUPITER_TIMEOUT` if needed

3. **"Jito submission failed"**
   - Verify Jito Block Engine URL is correct
   - Ensure tip account has sufficient SOL balance
   - Check transaction validity

### Debug Mode

Enable debug mode for verbose logging:
```bash
DEBUG=true LOG_LEVEL=debug make run
```

## 📄 License

[Add your license information here]

## 🙏 Acknowledgments

- [Jupiter](https://jup.ag/) for the DEX aggregation API
- [Jito Labs](https://www.jito.wtf/) for the Block Engine and MEV protection
- [Solana](https://solana.com/) blockchain platform
- [Gin](https://gin-gonic.com/) web framework

---

**Happy Trading! 🎉**
