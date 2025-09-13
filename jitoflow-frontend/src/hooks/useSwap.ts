import { useState, useCallback, useEffect } from 'react';
import { useWallet as useSolanaWallet } from '@solana/wallet-adapter-react';
import { Transaction } from '@solana/web3.js';
import {
    Token,
    QuoteResponse,
    TransactionStatus,
    TransactionState,
    DEFAULT_SLIPPAGE_BPS,
} from '@/types';
import { api, APIError } from '@/utils/api';
import { parseTokenAmount } from '@/utils/format';
import { useDebounce } from './useDebounce';

interface UseSwapProps {
    inputToken: Token | null;
    outputToken: Token | null;
    inputAmount: string;
    slippageBps?: number;
}

export function useSwap({
    inputToken,
    outputToken,
    inputAmount,
    slippageBps = DEFAULT_SLIPPAGE_BPS,
}: UseSwapProps) {
    const { publicKey, signTransaction } = useSolanaWallet();

    const [quote, setQuote] = useState<QuoteResponse | null>(null);
    const [transactionState, setTransactionState] = useState<TransactionState>({
        status: TransactionStatus.IDLE,
        message: 'Ready to swap',
    });

    // Debounce input amount to avoid too many API calls
    const debouncedInputAmount = useDebounce(inputAmount, 500);

    const fetchQuote = useCallback(async () => {
        if (!inputToken || !outputToken || !debouncedInputAmount) return;

        setTransactionState({
            status: TransactionStatus.FETCHING_QUOTE,
            message: 'Fetching quote...',
        });

        try {
            const amount = parseTokenAmount(debouncedInputAmount, inputToken);

            const quoteResponse = await api.getQuote({
                inputMint: inputToken.address,
                outputMint: outputToken.address,
                amount,
                slippageBps: slippageBps.toString(),
            });

            setQuote(quoteResponse);
            setTransactionState({
                status: TransactionStatus.QUOTE_READY,
                message: 'Quote ready',
            });
        } catch (error) {
            console.error('Error fetching quote:', error);
            setQuote(null);
            setTransactionState({
                status: TransactionStatus.ERROR,
                message: error instanceof APIError ? error.message : 'Failed to fetch quote',
                error: error instanceof Error ? error.message : 'Unknown error',
            });
        }
    }, [inputToken, outputToken, debouncedInputAmount, slippageBps]);

    // Reset quote when tokens change
    useEffect(() => {
        setQuote(null);
        setTransactionState({
            status: TransactionStatus.IDLE,
            message: 'Ready to swap',
        });
    }, [inputToken, outputToken]);

    // Fetch quote when inputs change
    useEffect(() => {
        if (
            !inputToken ||
            !outputToken ||
            !debouncedInputAmount ||
            parseFloat(debouncedInputAmount) <= 0 ||
            inputToken.address === outputToken.address
        ) {
            setQuote(null);
            setTransactionState({
                status: TransactionStatus.IDLE,
                message: 'Enter amount to get quote',
            });
            return;
        }

        fetchQuote();
    }, [inputToken, outputToken, debouncedInputAmount, slippageBps, fetchQuote]);

    const executeSwap = useCallback(async () => {
        if (!quote || !publicKey || !signTransaction) {
            throw new Error('Missing required data for swap');
        }

        setTransactionState({
            status: TransactionStatus.PREPARING_TRANSACTION,
            message: 'Preparing transaction...',
        });

        try {
            // Get swap transaction from backend
            const swapResponse = await api.getSwapTransaction({
                quoteResponse: quote,
                userPublicKey: publicKey.toString(),
            });

            setTransactionState({
                status: TransactionStatus.SIGNING,
                message: 'Please sign the transaction in your wallet...',
            });

            // Deserialize and sign transaction
            const transactionBuffer = Buffer.from(swapResponse.swapTransaction, 'base64');
            const transaction = Transaction.from(transactionBuffer);

            const signedTransaction = await signTransaction(transaction);
            const serializedTransaction = signedTransaction.serialize();
            const base64Transaction = Buffer.from(serializedTransaction).toString('base64');

            setTransactionState({
                status: TransactionStatus.SUBMITTING,
                message: 'Submitting to Jito Block Engine...',
            });

            // Submit signed transaction to Jito via backend
            const bundleResponse = await api.submitBundle({
                signedTransaction: base64Transaction,
            });

            setTransactionState({
                status: TransactionStatus.SUCCESS,
                message: 'Swap submitted successfully!',
                bundleId: bundleResponse.bundleId,
            });

            // Reset quote to allow new swap
            setQuote(null);

        } catch (error) {
            console.error('Error executing swap:', error);
            setTransactionState({
                status: TransactionStatus.ERROR,
                message: error instanceof APIError ? error.message : 'Failed to execute swap',
                error: error instanceof Error ? error.message : 'Unknown error',
            });
        }
    }, [quote, publicKey, signTransaction]);

    const resetTransaction = useCallback(() => {
        setTransactionState({
            status: TransactionStatus.IDLE,
            message: 'Ready to swap',
        });
    }, []);

    const canSwap = quote &&
        transactionState.status === TransactionStatus.QUOTE_READY &&
        publicKey &&
        signTransaction;

    return {
        quote,
        transactionState,
        canSwap: !!canSwap,
        fetchQuote,
        executeSwap,
        resetTransaction,
    };
}
