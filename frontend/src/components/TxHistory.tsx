import { useState } from 'react'

interface Transaction {
  hash: string
  from: string
  to: string
  value: string
  status: 'confirmed' | 'pending' | 'failed'
}

export default function TxHistory() {
  // For now, use a static demo list. In Phase 4, this will fetch from the backend.
  const [transactions] = useState<Transaction[]>([])

  return (
    <div className="bg-gray-900 rounded-xl border border-gray-800 p-4 flex-1">
      <h2 className="text-sm font-semibold text-white mb-4">Transaction History</h2>

      {transactions.length === 0 ? (
        <div className="text-center py-8">
          <div className="w-12 h-12 mx-auto mb-3 bg-gray-800 rounded-xl flex items-center justify-center">
            <span className="text-lg">&#x1F4CB;</span>
          </div>
          <p className="text-xs text-gray-500">
            No transactions yet. Use the AI agent to send ETH or deploy contracts.
          </p>
        </div>
      ) : (
        <div className="space-y-2">
          {transactions.map((tx) => (
            <div
              key={tx.hash}
              className="bg-gray-800 rounded-lg p-3 space-y-1.5"
            >
              <div className="flex justify-between items-center">
                <a
                  href={`https://sepolia.etherscan.io/tx/${tx.hash}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-xs font-mono text-blue-400 hover:text-blue-300 transition-colors"
                >
                  {tx.hash.slice(0, 10)}...{tx.hash.slice(-8)}
                </a>
                <span
                  className={`text-xs font-medium px-2 py-0.5 rounded-full ${
                    tx.status === 'confirmed'
                      ? 'bg-green-500/10 text-green-400'
                      : tx.status === 'pending'
                      ? 'bg-yellow-500/10 text-yellow-400'
                      : 'bg-red-500/10 text-red-400'
                  }`}
                >
                  {tx.status}
                </span>
              </div>
              <div className="flex justify-between text-xs text-gray-400">
                <span>
                  {tx.from.slice(0, 6)}...{tx.from.slice(-4)} →{' '}
                  {tx.to.slice(0, 6)}...{tx.to.slice(-4)}
                </span>
                <span className="text-white font-medium">{tx.value} ETH</span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
