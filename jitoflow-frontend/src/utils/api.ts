import {
    QuoteRequest,
    QuoteResponse,
    SwapRequest,
    SwapResponse,
    BundleRequest,
    BundleResponse,
    APIResponse,
} from '@/types';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

class APIError extends Error {
    constructor(
        message: string,
        public status?: number,
        public code?: string,
        public details?: string
    ) {
        super(message);
        this.name = 'APIError';
    }
}

async function apiRequest<T>(
    endpoint: string,
    options: RequestInit = {}
): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`;

    const config: RequestInit = {
        headers: {
            'Content-Type': 'application/json',
            ...options.headers,
        },
        ...options,
    };

    try {
        const response = await fetch(url, config);

        if (!response.ok) {
            throw new APIError(
                `HTTP error! status: ${response.status}`,
                response.status
            );
        }

        const data: APIResponse<T> = await response.json();

        if (!data.success) {
            throw new APIError(
                data.error?.message || 'API request failed',
                response.status,
                data.error?.code,
                data.error?.details
            );
        }

        return data.data as T;
    } catch (error) {
        if (error instanceof APIError) {
            throw error;
        }

        console.error('API request error:', error);
        throw new APIError(
            error instanceof Error ? error.message : 'Unknown error occurred'
        );
    }
}

export const api = {
    // Get quote from Jupiter via backend
    async getQuote(params: QuoteRequest): Promise<QuoteResponse> {
        const queryParams = new URLSearchParams();
        queryParams.append('inputMint', params.inputMint);
        queryParams.append('outputMint', params.outputMint);
        queryParams.append('amount', params.amount);

        if (params.slippageBps) {
            queryParams.append('slippageBps', params.slippageBps);
        }

        return apiRequest<QuoteResponse>(`/api/quote?${queryParams.toString()}`);
    },

    // Get swap transaction from Jupiter via backend
    async getSwapTransaction(request: SwapRequest): Promise<SwapResponse> {
        return apiRequest<SwapResponse>('/api/swap-transaction', {
            method: 'POST',
            body: JSON.stringify(request),
        });
    },

    // Submit bundle to Jito via backend
    async submitBundle(request: BundleRequest): Promise<BundleResponse> {
        return apiRequest<BundleResponse>('/api/submit_bundle', {
            method: 'POST',
            body: JSON.stringify(request),
        });
    },

    // Health check
    async healthCheck(): Promise<{ status: string; timestamp: string; services: Record<string, string> }> {
        return apiRequest<{ status: string; timestamp: string; services: Record<string, string> }>('/api/health');
    },
};

export { APIError };
