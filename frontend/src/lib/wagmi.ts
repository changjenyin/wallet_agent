import { http, createConfig } from 'wagmi'
import { sepolia } from 'wagmi/chains'
import { injected } from 'wagmi/connectors'

// Wagmi configuration for connecting to Sepolia testnet via MetaMask
export const wagmiConfig = createConfig({
  chains: [sepolia],
  connectors: [
    injected(), // MetaMask and other injected wallets
  ],
  transports: {
    [sepolia.id]: http(), // Uses the wallet's built-in RPC or public endpoint
  },
})
