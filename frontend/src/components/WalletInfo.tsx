import { useAccount, useBalance } from 'wagmi'
import { sepolia } from 'wagmi/chains'
import { useEffect, useState } from 'react'
import { useAgent, AgentWallet } from '../hooks/useAgent'

export default function WalletInfo() {
  const { address, isConnected } = useAccount()
  const { data: balance } = useBalance({ address, chainId: sepolia.id })
  const { getAgentWallet, createAgentWallet } = useAgent()
  const [agentWallet, setAgentWallet] = useState<AgentWallet | null>(null)
  const [loadingAgent, setLoadingAgent] = useState(false)

  // Fetch agent wallet on mount
  useEffect(() => {
    getAgentWallet().then(setAgentWallet)
  }, [getAgentWallet])

  const handleCreateAgentWallet = async () => {
    setLoadingAgent(true)
    const wallet = await createAgentWallet()
    if (wallet) setAgentWallet(wallet)
    setLoadingAgent(false)
  }

  return (
    <div className="bg-gray-900 rounded-xl border border-gray-800 p-4">
      <h2 className="text-sm font-semibold text-white mb-4">Wallet Info</h2>

      {/* User Wallet (MetaMask) */}
      <div className="mb-4">
        <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">
          Your Wallet (MetaMask)
        </h3>
        {isConnected ? (
          <div className="bg-gray-800 rounded-lg p-3 space-y-2">
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Address</span>
              <span className="text-xs font-mono text-gray-200">
                {address?.slice(0, 8)}...{address?.slice(-6)}
              </span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Balance</span>
              <span className="text-sm font-medium text-white">
                {balance ? `${parseFloat(balance.formatted).toFixed(4)} ${balance.symbol}` : '...'}
              </span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Network</span>
              <span className="text-xs text-yellow-400">Sepolia</span>
            </div>
          </div>
        ) : (
          <div className="bg-gray-800 rounded-lg p-3 text-center">
            <p className="text-xs text-gray-500">Connect MetaMask to see your wallet</p>
          </div>
        )}
      </div>

      {/* Agent Wallet (Server-side) */}
      <div>
        <h3 className="text-xs font-medium text-gray-400 uppercase tracking-wider mb-2">
          Agent Wallet (Server)
        </h3>
        {agentWallet?.address ? (
          <div className="bg-gray-800 rounded-lg p-3 space-y-2">
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Address</span>
              <span className="text-xs font-mono text-gray-200">
                {agentWallet.address.slice(0, 8)}...{agentWallet.address.slice(-6)}
              </span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Balance</span>
              <span className="text-sm font-medium text-white">
                {agentWallet.balance} {agentWallet.unit}
              </span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-xs text-gray-400">Network</span>
              <span className="text-xs text-yellow-400">{agentWallet.network}</span>
            </div>
          </div>
        ) : (
          <div className="bg-gray-800 rounded-lg p-3 text-center">
            <p className="text-xs text-gray-500 mb-2">No agent wallet created yet</p>
            <button
              onClick={handleCreateAgentWallet}
              disabled={loadingAgent}
              className="px-3 py-1.5 text-xs bg-purple-600 hover:bg-purple-500 disabled:bg-gray-700 text-white rounded-lg transition-colors"
            >
              {loadingAgent ? 'Creating...' : 'Create Agent Wallet'}
            </button>
          </div>
        )}
      </div>
    </div>
  )
}
