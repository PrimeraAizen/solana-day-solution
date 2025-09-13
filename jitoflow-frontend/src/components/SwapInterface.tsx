'use client';

import { useState, useEffect } from 'react';
import { Token, TOKENS, TransactionStatus } from '@/types';
import { useWallet } from '@/hooks/useWallet';
import { useSwap } from '@/hooks/useSwap';
import { TokenSelector } from './TokenSelector';
import { formatTokenAmount, formatPriceImpact, getSolscanUrl } from '@/utils/format';

export function SwapInterface() {
    const { connected } = useWallet();

    const [inputToken, setInputToken] = useState<Token>(TOKENS[0]); // Default to SOL
    const [outputToken, setOutputToken] = useState<Token>(TOKENS[1]); // Default to USDC
    const [inputAmount, setInputAmount] = useState('');

    const {
        quote,
        transactionState,
        canSwap,
        executeSwap,
        resetTransaction,
    } = useSwap({
        inputToken,
        outputToken,
        inputAmount,
    });

    // Swap tokens
    const handleSwapTokens = () => {
        setInputToken(outputToken);
        setOutputToken(inputToken);
        setInputAmount('');
    };

    // Handle input amount change
    const handleInputAmountChange = (value: string) => {
        // Only allow numbers and decimal point
        if (value === '' || /^\d*\.?\d*$/.test(value)) {
            setInputAmount(value);
        }
    };

    // Reset when transaction is successful
    useEffect(() => {
        if (transactionState.status === TransactionStatus.SUCCESS) {
            const timer = setTimeout(() => {
                setInputAmount('');
                resetTransaction();
            }, 5000); // Auto-reset after 5 seconds

            return () => clearTimeout(timer);
        }
    }, [transactionState.status, resetTransaction]);

    const priceImpact = quote ? formatPriceImpact(quote.priceImpactPct) : null;

    return (
        <div className="max-w-md mx-auto bg-white rounded-2xl shadow-xl p-6">
            <div className="mb-6">
                <h2 className="text-2xl font-bold text-gray-900 text-center">
                    Swap Tokens
                </h2>
                <p className="text-gray-600 text-center mt-2">
                    MEV-protected swaps via Jito
                </p>
            </div>

            {/* Input Token Section */}
            <div className="space-y-4">
                <div className="bg-gray-50 rounded-xl p-4">
                    <div className="flex justify-between items-start mb-3">
                        <TokenSelector
                            selectedToken={inputToken}
                            onTokenSelect={setInputToken}
                            excludeToken={outputToken}
                            label="From"
                        />
                    </div>

                    <input
                        type="text"
                        placeholder="0.0"
                        value={inputAmount}
                        onChange={(e) => handleInputAmountChange(e.target.value)}
                        className="w-full bg-transparent text-2xl font-semibold text-gray-900 placeholder-gray-400 border-none outline-none"
                        disabled={!connected}
                    />
                </div>

                {/* Swap Button */}
                <div className="flex justify-center">
                    <button
                        onClick={handleSwapTokens}
                        className="bg-gray-100 hover:bg-gray-200 p-2 rounded-full transition-colors"
                    >
                        <svg
                            className="w-6 h-6 text-gray-600"
                            fill="none"
                            stroke="currentColor"
                            viewBox="0 0 24 24"
                        >
                            <path
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                strokeWidth={2}
                                d="M7 16V4m0 0L3 8m4-4l4 4m6 0v12m0 0l4-4m-4 4l-4-4"
                            />
                        </svg>
                    </button>
                </div>

                {/* Output Token Section */}
                <div className="bg-gray-50 rounded-xl p-4">
                    <div className="flex justify-between items-start mb-3">
                        <TokenSelector
                            selectedToken={outputToken}
                            onTokenSelect={setOutputToken}
                            excludeToken={inputToken}
                            label="To"
                        />
                    </div>

                    <div className="text-2xl font-semibold text-gray-900">
                        {quote && outputToken
                            ? formatTokenAmount(quote.outAmount, outputToken)
                            : '0.0'
                        }
                    </div>
                </div>
            </div>

            {/* Quote Information */}
            {quote && (
                <div className="mt-4 p-4 bg-blue-50 rounded-xl">
                    <div className="space-y-2 text-sm">
                        <div className="flex justify-between">
                            <span className="text-gray-600">Rate:</span>
                            <span className="font-medium">
                                1 {inputToken?.symbol} = {
                                    inputToken && outputToken
                                        ? formatTokenAmount(
                                            (parseFloat(quote.outAmount) / parseFloat(quote.inAmount) * Math.pow(10, inputToken.decimals)).toString(),
                                            outputToken
                                        )
                                        : '0'
                                } {outputToken?.symbol}
                            </span>
                        </div>

                        {priceImpact && (
                            <div className="flex justify-between">
                                <span className="text-gray-600">Price Impact:</span>
                                <span className={`font-medium ${priceImpact.severity === 'high' ? 'text-red-600' :
                                        priceImpact.severity === 'medium' ? 'text-yellow-600' :
                                            'text-green-600'
                                    }`}>
                                    {priceImpact.formatted}
                                </span>
                            </div>
                        )}

                        <div className="flex justify-between">
                            <span className="text-gray-600">Route:</span>
                            <span className="font-medium text-right">
                                {quote.routePlan.map((step, index) => (
                                    <div key={index} className="text-xs">
                                        {step.swapInfo.label}
                                    </div>
                                ))}
                            </span>
                        </div>
                    </div>
                </div>
            )}

            {/* Transaction Status */}
            {transactionState.status !== TransactionStatus.IDLE && (
                <div className="mt-4 p-4 rounded-xl bg-gray-50">
                    <div className="flex items-center space-x-3">
                        {transactionState.status === TransactionStatus.SUCCESS ? (
                            <div className="flex-shrink-0 w-6 h-6 bg-green-100 rounded-full flex items-center justify-center">
                                <svg className="w-4 h-4 text-green-600" fill="currentColor" viewBox="0 0 20 20">
                                    <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                                </svg>
                            </div>
                        ) : transactionState.status === TransactionStatus.ERROR ? (
                            <div className="flex-shrink-0 w-6 h-6 bg-red-100 rounded-full flex items-center justify-center">
                                <svg className="w-4 h-4 text-red-600" fill="currentColor" viewBox="0 0 20 20">
                                    <path fillRule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clipRule="evenodd" />
                                </svg>
                            </div>
                        ) : (
                            <div className="flex-shrink-0 w-6 h-6">
                                <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-purple-600"></div>
                            </div>
                        )}

                        <div className="flex-1">
                            <p className="text-sm font-medium text-gray-900">
                                {transactionState.message}
                            </p>

                            {transactionState.bundleId && (
                                <a
                                    href={getSolscanUrl(transactionState.bundleId)}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="text-sm text-purple-600 hover:text-purple-800"
                                >
                                    View on Solscan →
                                </a>
                            )}

                            {transactionState.error && (
                                <p className="text-sm text-red-600 mt-1">
                                    {transactionState.error}
                                </p>
                            )}
                        </div>
                    </div>
                </div>
            )}

            {/* Swap Button */}
            <button
                onClick={executeSwap}
                disabled={!canSwap || !connected}
                className={`w-full mt-6 py-4 px-6 rounded-xl font-semibold text-lg transition-colors ${canSwap && connected
                        ? 'bg-purple-600 hover:bg-purple-700 text-white'
                        : 'bg-gray-300 text-gray-500 cursor-not-allowed'
                    }`}
            >
                {!connected
                    ? 'Connect Wallet to Swap'
                    : !canSwap
                        ? transactionState.status === TransactionStatus.FETCHING_QUOTE
                            ? 'Getting Quote...'
                            : 'Enter Amount'
                        : 'Swap Tokens'
                }
            </button>

            {/* MEV Protection Notice */}
            <div className="mt-4 p-3 bg-purple-50 rounded-lg">
                <div className="flex items-start space-x-2">
                    <div className="flex-shrink-0 w-5 h-5 bg-purple-100 rounded-full flex items-center justify-center mt-0.5">
                        <svg className="w-3 h-3 text-purple-600" fill="currentColor" viewBox="0 0 20 20">
                            <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
                        </svg>
                    </div>
                    <div>
                        <p className="text-sm font-medium text-purple-800">
                            MEV Protection Enabled
                        </p>
                        <p className="text-xs text-purple-600 mt-1">
                            Your transaction is protected from front-running via Jito Block Engine
                        </p>
                    </div>
                </div>
            </div>
        </div>
    );
}
