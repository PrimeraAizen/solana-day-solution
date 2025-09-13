# Jupiter API Configuration Guide

## 🌟 Overview

Jupiter is Solana's leading DEX aggregator that finds the best routes across all major DEXs. This guide covers how to configure and use Jupiter API with JitoFlow.

## 📍 Official Resources

- **Documentation**: https://station.jup.ag/docs/api/introduction
- **GitHub**: https://github.com/jup-ag/docs
- **Developer Discord**: https://discord.gg/jup

## 🔧 API Configuration

### Default Configuration (Recommended)

Your JitoFlow backend is already configured with the correct Jupiter V6 settings:

```bash
# Official Jupiter V6 API (Free, No API Key Required)
JUPITER_BASE_URL=https://quote-api.jup.ag
JUPITER_API_VERSION=v6
JUPITER_TIMEOUT=30s
JUPITER_RETRY_COUNT=3
JUPITER_RETRY_DELAY=1s
```

### 🎯 Available Endpoints

Jupiter V6 provides these main endpoints:

1. **Quote API**: `GET /v6/quote`
   - Get price quotes for token swaps
   - No authentication required
   - Rate limit: ~10 RPS for public usage

2. **Swap API**: `POST /v6/swap`
   - Get serialized swap transactions
   - No authentication required

3. **Tokens API**: `GET /v6/tokens`
   - Get list of supported tokens

4. **Price API**: `GET /v6/price`
   - Get current token prices

## 🚀 Usage Examples

### 1. Get Quote (Already implemented in JitoFlow)

```bash
# Example quote request
curl "https://quote-api.jup.ag/v6/quote?inputMint=So11111111111111111111111111111111111111112&outputMint=EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v&amount=1000000&slippageBps=50"
```

### 2. Get Swap Transaction

```bash
# Example swap request (POST)
curl -X POST 'https://quote-api.jup.ag/v6/swap' \
  -H 'Content-Type: application/json' \
  -d '{
    "quoteResponse": { ... },
    "userPublicKey": "WALLET_PUBLIC_KEY"
  }'
```

## ⚡ Rate Limits & Performance

### Public API Limits
- **Rate Limit**: ~10 requests per second
- **Burst**: Up to 20 requests
- **Timeout**: 30 seconds (recommended)
- **No API Key**: Required for basic usage

### Rate Limit Headers
```
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 9
X-RateLimit-Reset: 1640995200
```

## 🔄 Alternative Providers

If you need higher rate limits or dedicated infrastructure:

### 1. QuickNode Jupiter API
```bash
# QuickNode hosted Jupiter API
JUPITER_BASE_URL=https://api.quicknode.com/functions/rest/v1/functions/YOUR_ENDPOINT/call
# Requires QuickNode account and endpoint setup
# Features: Higher rate limits, SLA guarantees
```

### 2. Self-Hosted Jupiter
```bash
# Run your own Jupiter instance
JUPITER_BASE_URL=https://your-jupiter-instance.com
# Requires significant infrastructure
# Benefits: No rate limits, full control
```

### 3. Jupiter Pro (Coming Soon)
- Enhanced rate limits
- Priority routing
- Advanced features
- Paid tier with SLA

## 🛠️ Configuration in JitoFlow

### Environment Variables

```bash
# Copy the example environment file
cp env.example .env

# Edit your configuration
nano .env
```

### Required Settings

```bash
# Jupiter API (No changes needed for default setup)
JUPITER_BASE_URL=https://quote-api.jup.ag
JUPITER_API_VERSION=v6
JUPITER_TIMEOUT=30s
JUPITER_RETRY_COUNT=3
JUPITER_RETRY_DELAY=1s
```

### Optional Advanced Settings

```bash
# For high-volume applications
JUPITER_TIMEOUT=60s
JUPITER_RETRY_COUNT=5
JUPITER_RETRY_DELAY=2s

# Custom endpoint (if using alternative provider)
JUPITER_BASE_URL=https://your-custom-jupiter-endpoint.com
```

## 📊 Monitoring & Debugging

### Health Check Your Configuration

```bash
# Test your Jupiter API configuration
curl "https://quote-api.jup.ag/v6/quote?inputMint=So11111111111111111111111111111111111111112&outputMint=EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v&amount=1000000"
```

### Common Error Responses

```json
// Rate limit exceeded
{
  "error": "Too Many Requests",
  "message": "Rate limit exceeded. Try again later."
}

// Invalid parameters
{
  "error": "Bad Request",
  "message": "Invalid input mint address"
}

// Service unavailable
{
  "error": "Service Unavailable",
  "message": "Jupiter API is temporarily unavailable"
}
```

## 🔍 Supported Networks

Jupiter supports these Solana networks:

- **Mainnet-Beta**: Production (default)
- **Devnet**: Development testing
- **Testnet**: Integration testing

```bash
# Mainnet (default)
JUPITER_BASE_URL=https://quote-api.jup.ag

# Devnet (for testing)
JUPITER_BASE_URL=https://quote-api.jup.ag  # Same endpoint, different RPC
SOLANA_RPC_URL=https://api.devnet.solana.com
```

## 🚨 Best Practices

### 1. Error Handling
- Implement retry logic (already included in JitoFlow)
- Handle rate limit responses gracefully
- Log errors for monitoring

### 2. Performance Optimization
- Cache quote responses when appropriate
- Use connection pooling
- Implement circuit breakers for failures

### 3. Security
- No API keys to secure (public API)
- Validate all user inputs
- Sanitize responses before processing

### 4. Monitoring
- Track API response times
- Monitor error rates
- Set up alerts for failures

## 🐛 Troubleshooting

### Common Issues

1. **"Connection Timeout"**
   ```bash
   # Increase timeout
   JUPITER_TIMEOUT=60s
   ```

2. **"Rate Limited"**
   ```bash
   # Increase retry delay
   JUPITER_RETRY_DELAY=5s
   ```

3. **"Invalid Route"**
   - Check that both tokens are supported
   - Verify minimum swap amounts
   - Ensure sufficient liquidity

### Debug Mode

```bash
# Enable debug logging
DEBUG=true
LOG_LEVEL=debug

# Run the application
make run
```

## 📈 Scaling Considerations

### For High-Volume Applications

1. **Use Multiple Endpoints**
   - Distribute load across multiple providers
   - Implement endpoint failover

2. **Optimize Request Patterns**
   - Batch requests where possible
   - Cache frequently requested data

3. **Consider Paid Tiers**
   - QuickNode for guaranteed SLA
   - Custom Jupiter deployment for unlimited usage

## 🎯 Integration Status in JitoFlow

✅ **Already Configured**:
- Quote API integration
- Swap transaction generation
- Error handling and retries
- Timeout management

✅ **Production Ready**:
- Environment-based configuration
- Comprehensive error handling
- Rate limit compliance
- Health checks

## 📞 Support

- **Jupiter Discord**: https://discord.gg/jup
- **Documentation**: https://station.jup.ag/docs
- **GitHub Issues**: https://github.com/jup-ag/docs/issues

Your JitoFlow backend is already properly configured for Jupiter API usage. No additional setup is required for basic functionality! 🎉
