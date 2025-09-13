#!/usr/bin/env node

// Simple integration test script for JitoFlow Frontend
// This script tests basic functionality without requiring a browser

const { exec } = require('child_process');
const fs = require('fs');
const path = require('path');

console.log('🧪 JitoFlow Frontend Integration Test\n');

// Test 1: Check if all required files exist
console.log('1️⃣ Testing file structure...');
const requiredFiles = [
    'src/app/page.tsx',
    'src/app/layout.tsx',
    'src/components/SwapInterface.tsx',
    'src/components/WalletButton.tsx',
    'src/components/TokenSelector.tsx',
    'src/contexts/WalletContextProvider.tsx',
    'src/hooks/useSwap.ts',
    'src/hooks/useWallet.ts',
    'src/utils/api.ts',
    'src/types/index.ts',
    'next.config.js',
    'package.json',
];

let missingFiles = [];
requiredFiles.forEach(file => {
    if (!fs.existsSync(path.join(__dirname, '..', file))) {
        missingFiles.push(file);
    }
});

if (missingFiles.length === 0) {
    console.log('✅ All required files are present');
} else {
    console.log('❌ Missing files:', missingFiles);
    process.exit(1);
}

// Test 2: Check if build passes
console.log('\n2️⃣ Testing build...');
exec('npm run build', (error, stdout, stderr) => {
    if (error) {
        console.log('❌ Build failed:', error.message);
        process.exit(1);
    }
    console.log('✅ Build successful');

    // Test 3: Check if TypeScript compiles
    console.log('\n3️⃣ Testing TypeScript...');
    exec('npm run type-check', (error, stdout, stderr) => {
        if (error) {
            console.log('❌ TypeScript check failed:', error.message);
            process.exit(1);
        }
        console.log('✅ TypeScript check passed');

        // Test 4: Check environment configuration
        console.log('\n4️⃣ Testing environment configuration...');
        const envFile = path.join(__dirname, '..', '.env.local');
        if (fs.existsSync(envFile)) {
            console.log('✅ Environment file exists');
        } else {
            console.log('⚠️  Environment file not found, creating from example...');
            fs.copyFileSync(
                path.join(__dirname, '..', 'env.example'),
                envFile
            );
            console.log('✅ Environment file created');
        }

        console.log('\n🎉 All tests passed! Frontend is ready for development.');
        console.log('\n📋 Next steps:');
        console.log('1. Start the backend server (in the parent directory):');
        console.log('   cd ../');
        console.log('   make run');
        console.log('');
        console.log('2. Start the frontend development server:');
        console.log('   npm run dev');
        console.log('');
        console.log('3. Open http://localhost:3000 in your browser');
        console.log('');
        console.log('4. Connect your wallet and start swapping!');
    });
});

// Test 5: Check dependencies
console.log('\n5️⃣ Checking dependencies...');
const packageJson = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'package.json'), 'utf8'));
const requiredDeps = [
    '@solana/web3.js',
    '@solana/wallet-adapter-react',
    '@solana/wallet-adapter-wallets',
    'next',
    'react',
    'typescript'
];

const missingDeps = requiredDeps.filter(dep =>
    !packageJson.dependencies[dep] && !packageJson.devDependencies[dep]
);

if (missingDeps.length === 0) {
    console.log('✅ All required dependencies are installed');
} else {
    console.log('❌ Missing dependencies:', missingDeps);
}
