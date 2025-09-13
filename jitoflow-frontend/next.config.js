/** @type {import('next').NextConfig} */
const nextConfig = {
    experimental: {
        // Enable experimental features if needed
    },
    images: {
        domains: [
            'raw.githubusercontent.com', // For token logos from Solana token list
        ],
    },
    webpack: (config) => {
        // Handle binary files for Solana libraries
        config.resolve.fallback = {
            ...config.resolve.fallback,
            fs: false,
            net: false,
            tls: false,
        };

        // Ignore node-specific modules in browser
        config.externals.push('pino-pretty', 'lokijs', 'encoding');

        return config;
    },
    eslint: {
        // Ignore ESLint errors during builds (you can remove this for stricter builds)
        ignoreDuringBuilds: false,
    },
    typescript: {
        // Ignore TypeScript errors during builds (you can remove this for stricter builds)  
        ignoreBuildErrors: false,
    },
    env: {
        // Make environment variables available
        NEXT_PUBLIC_APP_NAME: 'JitoFlow',
        NEXT_PUBLIC_APP_VERSION: '1.0.0',
    },
};

module.exports = nextConfig;
