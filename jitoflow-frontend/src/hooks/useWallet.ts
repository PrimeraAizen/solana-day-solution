import { useConnection, useWallet as useSolanaWallet } from '@solana/wallet-adapter-react';
import { LAMPORTS_PER_SOL } from '@solana/web3.js';
import { useEffect, useState } from 'react';

export interface WalletInfo {
    connected: boolean;
    connecting: boolean;
    publicKey: string | null;
    balance: number | null;
    balanceFormatted: string;
}

export function useWallet(): WalletInfo & {
    connect: () => Promise<void>;
    disconnect: () => Promise<void>;
} {
    const { connection } = useConnection();
    const {
        publicKey,
        connected,
        connecting,
        connect,
        disconnect,
    } = useSolanaWallet();

    const [balance, setBalance] = useState<number | null>(null);

    useEffect(() => {
        if (!publicKey || !connected) {
            setBalance(null);
            return;
        }

        const fetchBalance = async () => {
            try {
                const lamports = await connection.getBalance(publicKey);
                setBalance(lamports / LAMPORTS_PER_SOL);
            } catch (error) {
                console.error('Error fetching balance:', error);
                setBalance(null);
            }
        };

        fetchBalance();

        // Subscribe to balance changes
        const subscriptionId = connection.onAccountChange(
            publicKey,
            (accountInfo) => {
                setBalance(accountInfo.lamports / LAMPORTS_PER_SOL);
            }
        );

        return () => {
            connection.removeAccountChangeListener(subscriptionId);
        };
    }, [connection, publicKey, connected]);

    const balanceFormatted = balance !== null
        ? `${balance.toFixed(4)} SOL`
        : '--';

    return {
        connected,
        connecting,
        publicKey: publicKey?.toString() || null,
        balance,
        balanceFormatted,
        connect,
        disconnect,
    };
}
