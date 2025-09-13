import { Token } from '@/types';

export function formatNumber(
    value: number | string,
    options?: {
        decimals?: number;
        compact?: boolean;
        currency?: string;
    }
): string {
    const num = typeof value === 'string' ? parseFloat(value) : value;

    if (isNaN(num)) return '0';

    const { decimals = 2, compact = false, currency } = options || {};

    if (compact && num >= 1000000) {
        return (num / 1000000).toFixed(1) + 'M';
    }

    if (compact && num >= 1000) {
        return (num / 1000).toFixed(1) + 'K';
    }

    const formatted = new Intl.NumberFormat('en-US', {
        minimumFractionDigits: 0,
        maximumFractionDigits: decimals,
        style: currency ? 'currency' : 'decimal',
        currency: currency || 'USD',
    }).format(num);

    return formatted;
}

export function formatTokenAmount(
    amount: string | number,
    token: Token,
    options?: { compact?: boolean }
): string {
    const num = typeof amount === 'string' ? parseFloat(amount) : amount;
    const actualAmount = num / Math.pow(10, token.decimals);

    return formatNumber(actualAmount, {
        decimals: getTokenDecimals(token),
        compact: options?.compact,
    });
}

export function parseTokenAmount(
    amount: string,
    token: Token
): string {
    const num = parseFloat(amount);
    if (isNaN(num)) return '0';

    return Math.floor(num * Math.pow(10, token.decimals)).toString();
}

export function getTokenDecimals(token: Token): number {
    // Show more decimals for tokens with smaller values
    if (token.symbol === 'SOL' || token.symbol === 'jitoSOL') return 4;
    if (token.symbol === 'USDC' || token.symbol === 'USDT') return 2;
    return Math.min(token.decimals, 6);
}

export function formatWalletAddress(
    address: string,
    chars: number = 4
): string {
    if (!address) return '';
    if (address.length <= chars * 2) return address;

    return `${address.slice(0, chars)}...${address.slice(-chars)}`;
}

export function formatPercentage(value: string | number): string {
    const num = typeof value === 'string' ? parseFloat(value) : value;
    if (isNaN(num)) return '0%';

    return `${(num * 100).toFixed(2)}%`;
}

export function formatPriceImpact(priceImpact: string): {
    formatted: string;
    severity: 'low' | 'medium' | 'high';
} {
    const impact = parseFloat(priceImpact);

    let severity: 'low' | 'medium' | 'high' = 'low';
    if (impact > 0.05) severity = 'high';      // > 5%
    else if (impact > 0.01) severity = 'medium'; // > 1%

    return {
        formatted: formatPercentage(impact),
        severity,
    };
}

export function formatTimeAgo(timestamp: number): string {
    const now = Date.now();
    const diff = now - timestamp;

    const seconds = Math.floor(diff / 1000);
    const minutes = Math.floor(seconds / 60);
    const hours = Math.floor(minutes / 60);
    const days = Math.floor(hours / 24);

    if (days > 0) return `${days}d ago`;
    if (hours > 0) return `${hours}h ago`;
    if (minutes > 0) return `${minutes}m ago`;
    return `${seconds}s ago`;
}

export function getSolscanUrl(
    identifier: string,
    type: 'tx' | 'address' | 'token' = 'tx',
    cluster: 'mainnet' | 'devnet' | 'testnet' = 'mainnet'
): string {
    const baseUrl = cluster === 'mainnet'
        ? 'https://solscan.io'
        : `https://solscan.io?cluster=${cluster}`;

    switch (type) {
        case 'tx':
            return `${baseUrl}/tx/${identifier}`;
        case 'address':
            return `${baseUrl}/account/${identifier}`;
        case 'token':
            return `${baseUrl}/token/${identifier}`;
        default:
            return baseUrl;
    }
}
