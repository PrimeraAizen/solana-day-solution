import type { Metadata } from 'next';
import { Inter } from 'next/font/google';
import './globals.css';
import { WalletContextProvider } from '@/contexts/WalletContextProvider';

const inter = Inter({ subsets: ['latin'] });

export const metadata: Metadata = {
  title: 'JitoFlow - MEV-Protected DEX Aggregator',
  description: 'Swap tokens on Solana with protection from MEV attacks via Jito Block Engine',
  keywords: ['Solana', 'DEX', 'Swap', 'MEV', 'Jito', 'DeFi'],
  authors: [{ name: 'JitoFlow Team' }],
  openGraph: {
    title: 'JitoFlow - MEV-Protected DEX Aggregator',
    description: 'Swap tokens on Solana with protection from MEV attacks via Jito Block Engine',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'JitoFlow - MEV-Protected DEX Aggregator',
    description: 'Swap tokens on Solana with protection from MEV attacks via Jito Block Engine',
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body className={inter.className}>
        <WalletContextProvider>
          {children}
        </WalletContextProvider>
      </body>
    </html>
  );
}