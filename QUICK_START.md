# 🚀 JitoFlow Quick Start Guide

## One-Command Setup and Launch

```bash
# Set up and run everything
make dev-fullstack
```

## Manual Step-by-Step

```bash
# 1. Set up both backend and frontend
make setup-all

# 2. Start both services
make start

# 3. Open http://localhost:3000 in your browser
```

## 📋 Available Commands

### 🎯 **Recommended Commands**

| Command | Description |
|---------|-------------|
| `make start` | **Start both services** (backend + frontend) |
| `make dev-fullstack` | **Setup and start everything** (one command) |
| `make stop-all` | **Stop all services** |
| `make status` | **Show available commands and help** |

### 🔧 **Setup Commands**

| Command | Description |
|---------|-------------|
| `make setup-all` | Set up both backend and frontend |
| `make setup` | Set up backend only |
| `make setup-frontend` | Set up frontend only |

### 🏃 **Run Commands**

| Command | Description |
|---------|-------------|
| `make start` | Start both services (alias for `run-fullstack`) |
| `make run-fullstack` | Start both services with proper process management |
| `make run` | Start backend only (port 8080) |
| `make run-frontend` | Start frontend only (port 3000) |

### 🏗️ **Build Commands**

| Command | Description |
|---------|-------------|
| `make build-all` | Build both backend and frontend |
| `make build` | Build backend only |
| `make build-frontend` | Build frontend only |

### 🧹 **Utility Commands**

| Command | Description |
|---------|-------------|
| `make clean-all` | Clean all build artifacts |
| `make test-all` | Run all tests |
| `make help` | Show detailed help |

## 🌐 Service URLs

| Service | URL | Description |
|---------|-----|-------------|
| **Frontend** | http://localhost:3000 | Main DEX interface |
| **Backend** | http://localhost:8080 | API server |
| **Health Check** | http://localhost:8080/api/health | Backend health status |

## ⚙️ Configuration

### Backend Configuration (`.env`)
```bash
# Copy example and edit
cp env.example .env
nano .env

# Required: Set your Jito tip account key
JITO_TIP_ACCOUNT_KEY=your_base64_encoded_private_key
```

### Frontend Configuration (`.env.local`)
```bash
# Automatically created by setup commands
# Default configuration should work for local development
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
```

## 🔑 Generate Jito Tip Account

```bash
# Generate a new Solana keypair (requires Solana CLI)
make generate-keypair

# Then encode it for the .env file
base64 < tip-account.json
```

## 🐛 Troubleshooting

### Services Won't Start
```bash
# Stop any existing services
make stop-all

# Clean and restart
make clean-all
make setup-all
make start
```

### Frontend Build Issues
```bash
# Reinstall frontend dependencies
cd jitoflow-frontend
rm -rf node_modules package-lock.json
npm install
cd ..
```

### Backend Build Issues
```bash
# Clean Go modules
go clean -modcache
go mod download
go mod tidy
```

## 🎯 Development Workflow

1. **First Time Setup**:
   ```bash
   make dev-fullstack
   ```

2. **Daily Development**:
   ```bash
   make start
   ```

3. **Stop When Done**:
   ```bash
   make stop-all
   # or just Ctrl+C
   ```

4. **Before Committing**:
   ```bash
   make test-all
   make build-all
   ```

## 📱 Using the DEX

1. Open http://localhost:3000
2. Click "Connect Wallet"
3. Choose your wallet (Phantom, Solflare, etc.)
4. Select tokens to swap
5. Enter amount
6. Click "Swap Tokens"
7. Sign the transaction
8. Your swap is protected by Jito MEV protection!

## 🆘 Need Help?

- Run `make help` for detailed commands
- Run `make status` for quick overview
- Check `README.md` for full documentation
- Check `docs/JUPITER_API.md` for Jupiter API details

Happy trading! 🎉
