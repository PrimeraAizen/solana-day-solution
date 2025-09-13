'use client';

import { useState } from 'react';
import Image from 'next/image';
import { Token, TOKENS } from '@/types';

interface TokenSelectorProps {
    selectedToken: Token | null;
    onTokenSelect: (token: Token) => void;
    excludeToken?: Token | null;
    label: string;
}

export function TokenSelector({
    selectedToken,
    onTokenSelect,
    excludeToken,
    label,
}: TokenSelectorProps) {
    const [isOpen, setIsOpen] = useState(false);

    const availableTokens = TOKENS.filter(
        (token) => !excludeToken || token.address !== excludeToken.address
    );

    const handleTokenSelect = (token: Token) => {
        onTokenSelect(token);
        setIsOpen(false);
    };

    return (
        <div className="relative">
            <label className="block text-sm font-medium text-gray-700 mb-2">
                {label}
            </label>

            <button
                onClick={() => setIsOpen(!isOpen)}
                className="w-full bg-white border border-gray-300 rounded-lg px-4 py-3 text-left shadow-sm hover:border-gray-400 focus:outline-none focus:ring-2 focus:ring-purple-500 focus:border-transparent"
            >
                {selectedToken ? (
                    <div className="flex items-center justify-between">
                        <div className="flex items-center space-x-3">
                            {selectedToken.logoURI && (
                                <Image
                                    src={selectedToken.logoURI}
                                    alt={selectedToken.symbol}
                                    width={24}
                                    height={24}
                                    className="w-6 h-6 rounded-full"
                                />
                            )}
                            <div>
                                <div className="font-medium text-gray-900">
                                    {selectedToken.symbol}
                                </div>
                                <div className="text-sm text-gray-500">
                                    {selectedToken.name}
                                </div>
                            </div>
                        </div>
                        <svg
                            className={`w-5 h-5 text-gray-400 transition-transform ${isOpen ? 'transform rotate-180' : ''
                                }`}
                            fill="none"
                            stroke="currentColor"
                            viewBox="0 0 24 24"
                        >
                            <path
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                strokeWidth={2}
                                d="M19 9l-7 7-7-7"
                            />
                        </svg>
                    </div>
                ) : (
                    <div className="flex items-center justify-between">
                        <span className="text-gray-500">Select a token</span>
                        <svg
                            className={`w-5 h-5 text-gray-400 transition-transform ${isOpen ? 'transform rotate-180' : ''
                                }`}
                            fill="none"
                            stroke="currentColor"
                            viewBox="0 0 24 24"
                        >
                            <path
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                strokeWidth={2}
                                d="M19 9l-7 7-7-7"
                            />
                        </svg>
                    </div>
                )}
            </button>

            {isOpen && (
                <div className="absolute top-full left-0 right-0 z-10 mt-1 bg-white border border-gray-300 rounded-lg shadow-lg">
                    <div className="py-1">
                        {availableTokens.map((token) => (
                            <button
                                key={token.address}
                                onClick={() => handleTokenSelect(token)}
                                className="w-full px-4 py-3 text-left hover:bg-gray-50 focus:outline-none focus:bg-gray-50"
                            >
                                <div className="flex items-center space-x-3">
                                    {token.logoURI && (
                                        <Image
                                            src={token.logoURI}
                                            alt={token.symbol}
                                            width={24}
                                            height={24}
                                            className="w-6 h-6 rounded-full"
                                        />
                                    )}
                                    <div>
                                        <div className="font-medium text-gray-900">
                                            {token.symbol}
                                        </div>
                                        <div className="text-sm text-gray-500">
                                            {token.name}
                                        </div>
                                    </div>
                                </div>
                            </button>
                        ))}
                    </div>
                </div>
            )}
        </div>
    );
}
