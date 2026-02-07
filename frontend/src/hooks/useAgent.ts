import { useState, useCallback } from 'react'

const API_BASE = import.meta.env.VITE_API_URL || ''

export interface ChatMessage {
  role: 'user' | 'agent'
  content: string
  timestamp: Date
}

export interface AgentWallet {
  address: string
  balance: string
  unit: string
  network: string
  message?: string
}

// useAgent hook for communicating with the Go backend AI agent
export function useAgent() {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const sendMessage = useCallback(async (message: string) => {
    setLoading(true)
    setError(null)

    // Add user message immediately
    const userMsg: ChatMessage = {
      role: 'user',
      content: message,
      timestamp: new Date(),
    }
    setMessages(prev => [...prev, userMsg])

    try {
      const res = await fetch(`${API_BASE}/api/chat`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          message,
          session_id: 'default',
        }),
      })

      if (!res.ok) {
        const err = await res.json()
        throw new Error(err.error || 'Request failed')
      }

      const data = await res.json()
      const agentMsg: ChatMessage = {
        role: 'agent',
        content: data.reply,
        timestamp: new Date(),
      }
      setMessages(prev => [...prev, agentMsg])
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Unknown error'
      setError(errorMessage)
      const errorMsg: ChatMessage = {
        role: 'agent',
        content: `Error: ${errorMessage}`,
        timestamp: new Date(),
      }
      setMessages(prev => [...prev, errorMsg])
    } finally {
      setLoading(false)
    }
  }, [])

  const getAgentWallet = useCallback(async (): Promise<AgentWallet | null> => {
    try {
      const res = await fetch(`${API_BASE}/api/wallet`)
      if (!res.ok) return null
      return await res.json()
    } catch {
      return null
    }
  }, [])

  const createAgentWallet = useCallback(async (): Promise<AgentWallet | null> => {
    try {
      const res = await fetch(`${API_BASE}/api/wallet/create`, { method: 'POST' })
      if (!res.ok) return null
      return await res.json()
    } catch {
      return null
    }
  }, [])

  return {
    messages,
    loading,
    error,
    sendMessage,
    getAgentWallet,
    createAgentWallet,
  }
}
