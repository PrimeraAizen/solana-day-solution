'use client';

import { useWalletModal } from '@solana/wallet-adapter-react-ui';
import { useWallet } from '@/hooks/useWallet';
import { formatWalletAddress } from '@/utils/format';

export function WalletButton() {
    const { visible, setVisible } = useWalletModal();
    const { connected, connecting, publicKey, balanceFormatted, disconnect } = useWallet();

    const handleClick = () => {
        if (connected) {
            disconnect();
        } else {
            setVisible(!visible);
        }
    };

    if (connected && publicKey) {
        return (
            <div className="flex items-center gap-3">
                <div className="text-right">
                    <div className="text-sm font-medium text-gray-900">
                        {formatWalletAddress(publicKey)}
                    </div>
                    <div className="text-xs text-gray-500">
                        {balanceFormatted}
                    </div>
                </div>
                <button
                    onClick={handleClick}
                    className="bg-red-600 hover:bg-red-700 text-white px-4 py-2 rounded-lg font-medium transition-colors"
                >
                    Disconnect
                </button>
            </div>
        );
    }

    return (
        <button
            onClick={handleClick}
            disabled={connecting}
            className="bg-purple-600 hover:bg-purple-700 disabled:bg-purple-400 text-white px-6 py-2 rounded-lg font-medium transition-colors"
        >
            {connecting ? 'Connecting...' : 'Connect Wallet'}
        </button>
    );
}
