# 🚀 JitoFlow Frontend

A Next.js frontend for the JitoFlow DEX Aggregator - providing MEV-protected token swaps on Solana.

## ✨ Features

- **🔐 MEV Protection**: Protected from front-running via Jito Block Engine
- **🔄 Token Swapping**: Intuitive interface for swapping Solana tokens
- **👛 Wallet Integration**: Support for Phantom, Solflare, Backpack, and Trust Wallet
- **📊 Real-time Quotes**: Live pricing with Jupiter aggregation
- **🎨 Modern UI**: Clean, responsive design with Tailwind CSS
- **⚡ Fast & Reliable**: Built with Next.js 15 and TypeScript

## 🛠️ Technology Stack

- **Framework**: Next.js 15 with TypeScript
- **Styling**: Tailwind CSS
- **Solana Integration**: 
  - `@solana/web3.js` - Core Solana functionality
  - `@solana/wallet-adapter-react` - Wallet connections
  - `@solana/wallet-adapter-wallets` - Wallet implementations
- **State Management**: React hooks and context
- **API Communication**: Fetch API with custom utilities

## 🚀 Quick Start

### Prerequisites

- Node.js 18+ 
- npm or yarn
- JitoFlow backend running (see parent directory)

### Installation

1. **Install dependencies**:
   ```bash
   npm install
   ```

2. **Set up environment variables**:
   ```bash
   cp env.example .env.local
   ```

3. **Configure your environment** (`.env.local`):
   ```bash
   # Backend API URL
   NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
   
   # Solana RPC (optional - uses public endpoint if not set)
   NEXT_PUBLIC_SOLANA_RPC_URL=https://api.mainnet-beta.solana.com
   ```

4. **Start development server**:
   ```bash
   npm run dev
   ```

5. **Open your browser**:
   ```
   http://localhost:3000
   ```

## 📁 Project Structure

```
src/
├── app/                    # Next.js 15 app directory
│   ├── layout.tsx         # Root layout with wallet provider
│   ├── page.tsx           # Main swap interface page
│   └── globals.css        # Global styles
├── components/            # React components
│   ├── WalletButton.tsx   # Wallet connection button
│   ├── TokenSelector.tsx  # Token selection dropdown
│   └── SwapInterface.tsx  # Main swap interface
├── contexts/              # React contexts
│   └── WalletContextProvider.tsx  # Solana wallet provider
├── hooks/                 # Custom React hooks
│   ├── useWallet.ts       # Wallet connection logic
│   ├── useSwap.ts         # Swap functionality
│   └── useDebounce.ts     # Input debouncing
├── types/                 # TypeScript type definitions
│   └── index.ts           # Shared types and interfaces
└── utils/                 # Utility functions
    ├── api.ts             # Backend API communication
    └── format.ts          # Formatting helpers
```

## 🔧 Development

### Available Scripts

```bash
# Start development server
npm run dev

# Build for production
npm run build

# Start production server
npm run start

# Run linting
npm run lint

# Fix linting issues
npm run lint:fix

# Type checking
npm run type-check

# Clean build artifacts
npm run clean

# Build and preview
npm run preview
```

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `NEXT_PUBLIC_API_BASE_URL` | Backend API URL | `http://localhost:8080` |
| `NEXT_PUBLIC_SOLANA_RPC_URL` | Solana RPC endpoint | Public mainnet RPC |
| `NEXT_PUBLIC_APP_ENV` | Environment | `development` |
| `NEXT_PUBLIC_DEBUG` | Debug mode | `true` |

## 🎯 Usage

### 1. Connect Wallet
- Click "Connect Wallet" in the header
- Choose from supported wallets (Phantom, Solflare, etc.)
- Approve the connection

### 2. Select Tokens
- Choose input token (what you're swapping from)
- Choose output token (what you're swapping to)
- Supported tokens: SOL, USDC, USDT, jitoSOL

### 3. Enter Amount
- Enter the amount you want to swap
- Quote will automatically update (debounced)
- View price impact and route information

### 4. Execute Swap
- Click "Swap Tokens" when ready
- Sign the transaction in your wallet
- Transaction is submitted to Jito Block Engine
- View transaction on Solscan

## 🔗 Integration with Backend

The frontend communicates with the JitoFlow backend via REST API:

### API Endpoints Used

1. **GET `/api/quote`** - Get swap quotes
2. **POST `/api/swap-transaction`** - Get signed transaction
3. **POST `/api/submit_bundle`** - Submit to Jito Block Engine
4. **GET `/api/health`** - Health check

### Error Handling

- Comprehensive error handling for API failures
- User-friendly error messages
- Automatic retry logic for transient failures
- Transaction status tracking throughout the process

## 🎨 UI/UX Features

### Responsive Design
- Mobile-first approach
- Tablet and desktop optimized
- Touch-friendly interface

### User Experience
- Real-time quote updates
- Loading states and progress indicators
- Success/error feedback
- Transaction status tracking
- MEV protection indicators

### Accessibility
- Keyboard navigation support
- Screen reader friendly
- High contrast mode support
- Focus management

## 🔐 Security

### Best Practices
- Never stores private keys
- Uses wallet adapter for secure signing
- Environment variables for configuration
- Input validation and sanitization
- XSS protection via React

### MEV Protection
- All transactions routed through Jito Block Engine
- Private mempool submission
- Front-running protection
- Clear user notifications about protection status

## 🚀 Deployment

### Vercel (Recommended)

1. **Connect repository to Vercel**
2. **Set environment variables**:
   ```bash
   NEXT_PUBLIC_API_BASE_URL=https://your-backend-domain.com
   NEXT_PUBLIC_SOLANA_RPC_URL=https://your-rpc-endpoint.com
   NEXT_PUBLIC_APP_ENV=production
   NEXT_PUBLIC_DEBUG=false
   ```
3. **Deploy**

### Docker

```dockerfile
# Use in production
FROM node:18-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production
COPY . .
RUN npm run build

FROM node:18-alpine AS runner
WORKDIR /app
COPY --from=builder /app/public ./public
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
EXPOSE 3000
CMD ["node", "server.js"]
```

### Environment-Specific Configuration

#### Development
```bash
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080
NEXT_PUBLIC_APP_ENV=development
NEXT_PUBLIC_DEBUG=true
```

#### Production
```bash
NEXT_PUBLIC_API_BASE_URL=https://api.jitoflow.com
NEXT_PUBLIC_SOLANA_RPC_URL=https://your-premium-rpc.com
NEXT_PUBLIC_APP_ENV=production
NEXT_PUBLIC_DEBUG=false
```

## 🧪 Testing

### Manual Testing Checklist

- [ ] Wallet connection works with all supported wallets
- [ ] Token selection updates quotes correctly
- [ ] Amount input validates properly
- [ ] Quotes fetch and display correctly
- [ ] Swap execution completes successfully
- [ ] Error states display appropriately
- [ ] Responsive design works on all devices
- [ ] MEV protection notifications appear

### Test with Different Scenarios

1. **Happy Path**: Normal swap execution
2. **Error Cases**: Network errors, insufficient balance
3. **Edge Cases**: Very small/large amounts, high slippage
4. **Wallet Issues**: Disconnection, transaction rejection

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📚 Additional Resources

- [Next.js Documentation](https://nextjs.org/docs)
- [Solana Wallet Adapter](https://github.com/solana-labs/wallet-adapter)
- [Jupiter API Documentation](https://station.jup.ag/docs/api/introduction)
- [Jito Block Engine](https://www.jito.wtf/)
- [Tailwind CSS](https://tailwindcss.com/docs)

## 🆘 Troubleshooting

### Common Issues

1. **Wallet not connecting**:
   - Ensure wallet extension is installed
   - Try refreshing the page
   - Check browser console for errors

2. **Quotes not loading**:
   - Verify backend is running
   - Check API_BASE_URL configuration
   - Ensure network connectivity

3. **Transaction failing**:
   - Check wallet has sufficient SOL for fees
   - Verify token balances
   - Try reducing amount or increasing slippage

4. **Build errors**:
   - Clear `.next` directory
   - Delete `node_modules` and reinstall
   - Check for TypeScript errors

## 📄 License

This project is part of the JitoFlow DEX Aggregator system.

---

**Happy Trading! 🎉**