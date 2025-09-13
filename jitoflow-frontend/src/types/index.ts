// Types for JitoFlow Frontend

export interface Token {
    address: string;
    symbol: string;
    name: string;
    decimals: number;
    logoURI?: string;
}

export interface QuoteRequest {
    inputMint: string;
    outputMint: string;
    amount: string;
    slippageBps?: string;
}

export interface QuoteResponse {
    inputMint: string;
    inAmount: string;
    outputMint: string;
    outAmount: string;
    otherAmountThreshold: string;
    swapMode: string;
    slippageBps: number;
    priceImpactPct: string;
    routePlan: RoutePlanStep[];
    contextSlot: number;
    timeTaken: number;
}

export interface RoutePlanStep {
    swapInfo: SwapInfo;
    percent: number;
}

export interface SwapInfo {
    ammKey: string;
    label: string;
    inputMint: string;
    outputMint: string;
    inAmount: string;
    outAmount: string;
    feeAmount: string;
    feeMint: string;
}

export interface SwapRequest {
    quoteResponse: QuoteResponse;
    userPublicKey: string;
}

export interface SwapResponse {
    swapTransaction: string;
    lastValidBlockHeight: number;
}

export interface BundleRequest {
    signedTransaction: string;
}

export interface BundleResponse {
    bundleId: string;
}

export interface APIResponse<T> {
    success: boolean;
    data?: T;
    error?: {
        code: string;
        message: string;
        details?: string;
    };
}

export enum TransactionStatus {
    IDLE = 'idle',
    FETCHING_QUOTE = 'fetching_quote',
    QUOTE_READY = 'quote_ready',
    PREPARING_TRANSACTION = 'preparing_transaction',
    SIGNING = 'signing',
    SUBMITTING = 'submitting',
    SUCCESS = 'success',
    ERROR = 'error',
}

export interface TransactionState {
    status: TransactionStatus;
    message: string;
    bundleId?: string;
    signature?: string;
    error?: string;
}

// Predefined tokens for MVP
export const TOKENS: Token[] = [
    {
        address: 'So11111111111111111111111111111111111111112',
        symbol: 'SOL',
        name: 'Solana',
        decimals: 9,
        logoURI: 'https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/So11111111111111111111111111111111111111112/logo.png',
    },
    {
        address: 'EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v',
        symbol: 'USDC',
        name: 'USD Coin',
        decimals: 6,
        logoURI: 'https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v/logo.png',
    },
    {
        address: 'Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB',
        symbol: 'USDT',
        name: 'Tether USD',
        decimals: 6,
        logoURI: 'https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB/logo.png',
    },
    {
        address: 'J1toso1uCk3RLmjorhTtrVwY9HJ7X8V9yYac6Y7kGCPn',
        symbol: 'jitoSOL',
        name: 'Jito Staked SOL',
        decimals: 9,
        logoURI: 'https://raw.githubusercontent.com/solana-labs/token-list/main/assets/mainnet/J1toso1uCk3RLmjorhTtrVwY9HJ7X8V9yYac6Y7kGCPn/logo.png',
    },
];

export const DEFAULT_SLIPPAGE_BPS = 50; // 0.5%
