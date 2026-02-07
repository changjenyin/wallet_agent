# Wallet Agent — Design Document

## AI-Powered Blockchain Wallet dApp

**Version**: 1.0
**Last Updated**: February 7, 2026

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Tech Stack](#2-tech-stack)
3. [Architecture & Data Flow](#3-architecture--data-flow)
4. [Project Structure](#4-project-structure)
5. [CI/CD Pipeline](#5-cicd-pipeline)
6. [Component Breakdown](#6-component-breakdown)
7. [API Design](#7-api-design)
8. [Setup & Deployment](#8-setup--deployment)
9. [Implementation Roadmap](#9-implementation-roadmap)
10. [Glossary](#10-glossary)

---

## 1. Project Overview

A full-stack web service where an **AI agent** (built in Go with LangChainGo) can create wallets, check balances, send transactions, and interact with smart contracts on the **Ethereum Sepolia testnet**. A **React-based frontend** provides a chat-like UI to interact with the agent and visualize on-chain activity.

### Goals

- **Learn** how decentralized wallet transactions work end-to-end
- **Learn** how AI agents create, deploy, and interact with blockchain
- **Build** a working MVP combining both technologies into a web service
- **Practice** modern SaaS patterns: CI/CD, staging/production, Docker, GitHub Actions

### Non-Goals (for MVP)

- Production-grade security (private key management, HSMs)
- Mainnet deployment (we use Sepolia testnet only)
- Multi-user authentication (single-user demo)
- High availability or scaling

---

## 2. Tech Stack

All services selected have **free tiers** sufficient for learning and MVP development.

| Layer             | Technology                   | Why                                         |
| ----------------- | ---------------------------- | ------------------------------------------- |
| **Frontend**      | React 18 + Vite + TypeScript | Fast dev, great dApp ecosystem              |
| **Wallet SDK**    | Wagmi v2 + viem              | Modern React hooks for wallets              |
| **Styling**       | Tailwind CSS                 | Utility-first, rapid prototyping            |
| **Backend**       | Go 1.23+                     | Performance, strong blockchain libraries    |
| **HTTP Router**   | chi                          | Lightweight, idiomatic Go router            |
| **AI Agent**      | LangChainGo (v0.1.14)        | Go-native agent framework with tool support |
| **Blockchain**    | go-ethereum (v1.16.x)        | Official Ethereum Go client library         |
| **LLM**           | Google Gemini API             | 1,500 req/day free, multimodal              |
| **Testnet**       | Sepolia                      | Primary Ethereum testnet (2024+)            |
| **RPC Provider**  | Alchemy (free tier)           | Reliable, generous free tier                |
| **CI/CD**         | GitHub Actions                | Free for public repos, native integration   |
| **Frontend Host** | Vercel                        | Free, auto-deploy from GitHub               |
| **Backend Host**  | Render                        | Free tier with Docker support               |

---

## 3. Architecture & Data Flow

### 3.1 High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│  Browser                                                        │
│  ┌──────────────────┐  ┌──────────────────┐                     │
│  │  React App        │  │  MetaMask Wallet  │                    │
│  │  (Vercel)         │  │  (Browser Ext)    │                    │
│  └────────┬─────────┘  └────────┬─────────┘                     │
│           │                      │                               │
└───────────┼──────────────────────┼───────────────────────────────┘
            │ REST API             │ JSON-RPC
            ▼                      ▼
┌──────────────────┐    ┌──────────────────┐
│  Go Backend       │    │  Alchemy RPC      │
│  (Render)         │    │  (Sepolia)        │
│  ┌──────────────┐ │    └────────┬─────────┘
│  │ AI Agent      │ │             │
│  │ (LangChainGo) │─┼─────┐      │
│  └──────────────┘ │     │      │
│  ┌──────────────┐ │     │      ▼
│  │ Blockchain    │ │     │  ┌──────────────────┐
│  │ Tools         │─┼─────┼─▶│  Sepolia Testnet  │
│  └──────────────┘ │     │  └──────────────────┘
└──────────────────┘     │
                          ▼
                   ┌──────────────────┐
                   │  Gemini LLM API   │
                   └──────────────────┘
```

### 3.2 How Decentralized Wallet Transactions Work

When a user sends ETH through their browser wallet:

1. **User** types "Send 0.01 ETH to 0xABC..." in the UI
2. **Frontend** constructs a transaction object (to, value, gas)
3. **MetaMask** pops up asking the user to review and sign
4. **User** clicks "Confirm" — MetaMask signs the tx with the user's private key
5. **MetaMask** broadcasts the signed transaction to Sepolia via Alchemy RPC
6. **Sepolia validators** include the transaction in a block
7. **Frontend** receives the transaction hash and polls for confirmation

**Key Insight**: The private key **never leaves** the user's wallet. The backend never sees it. This is the fundamental security model of decentralized transactions.

### 3.3 How the AI Agent Interacts with Blockchain

The AI agent uses a **ReAct (Reasoning + Acting)** pattern:

1. **User** sends a natural language message: "What's the balance of 0xABC?"
2. **Backend** forwards the message to the LangChainGo agent
3. **Agent** sends the message + available tool descriptions to **Gemini LLM**
4. **Gemini** reasons about which tool to call and responds with a tool call: `get_balance("0xABC")`
5. **Agent** executes the tool — calls `eth_getBalance` via Alchemy RPC
6. **Agent** sends the tool result back to Gemini
7. **Gemini** formulates a human-readable response: "The balance of 0xABC is 1.5 ETH"
8. **Backend** returns the response to the frontend

**Agent Tools**:

| Tool               | Description                              | Blockchain Operation     |
| ------------------- | ---------------------------------------- | ------------------------ |
| `create_wallet`     | Generate a new Ethereum keypair          | Local key generation     |
| `get_balance`       | Query ETH balance for an address         | `eth_getBalance` RPC     |
| `send_eth`          | Send ETH from server-managed wallet      | `eth_sendRawTransaction` |
| `get_tx_status`     | Check if a transaction is confirmed      | `eth_getTransactionReceipt` |
| `get_gas_price`     | Get current gas price estimate           | `eth_gasPrice` RPC       |
| `deploy_contract`   | Deploy a Solidity contract               | Contract creation tx     |
| `call_contract`     | Read data from a deployed contract       | `eth_call` RPC           |

### 3.4 Two Wallet Models

This project demonstrates **two** wallet interaction patterns:

1. **Client-Side Wallet (MetaMask)**: The user connects their own wallet via the browser. Transactions are signed client-side. This is the standard dApp pattern.

2. **Server-Side Wallet (AI Agent)**: The backend manages a wallet whose private key is stored server-side. The AI agent can autonomously sign and send transactions. This is the "AI agent" pattern — useful for automated trading, bots, etc.

---

## 4. Project Structure

```
wallet_agent/
├── docs/
│   └── DESIGN.md                 # This design document
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   │   ├── ChatPanel.tsx      # Chat UI with AI agent
│   │   │   ├── WalletInfo.tsx     # Connected wallet display
│   │   │   ├── TxHistory.tsx      # Transaction history list
│   │   │   └── Layout.tsx         # App shell layout
│   │   ├── hooks/
│   │   │   └── useAgent.ts        # Backend API hook
│   │   ├── lib/
│   │   │   └── wagmi.ts           # Wagmi config + chains
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── postcss.config.js
│   └── tsconfig.json
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go            # HTTP server entry point
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handler.go         # HTTP request handlers
│   │   │   ├── middleware.go       # CORS, logging, recovery
│   │   │   └── router.go          # Route definitions
│   │   ├── agent/
│   │   │   ├── agent.go           # LangChainGo agent setup
│   │   │   └── prompts.go         # System prompts for the LLM
│   │   ├── tools/
│   │   │   ├── wallet.go          # create_wallet, get_balance
│   │   │   ├── transaction.go     # send_eth, get_tx_status
│   │   │   ├── contract.go        # deploy_contract, call_contract
│   │   │   └── gas.go             # get_gas_price
│   │   ├── blockchain/
│   │   │   ├── client.go          # Ethereum RPC client wrapper
│   │   │   └── wallet.go          # Key management (in-memory)
│   │   └── config/
│   │       └── config.go          # Env-based configuration
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
├── contracts/
│   └── SimpleStorage.sol          # Learning smart contract
├── .github/
│   └── workflows/
│       ├── ci.yml                 # Lint + test on every PR
│       ├── deploy-staging.yml     # Deploy to staging on PR
│       └── deploy-production.yml  # Deploy to production on merge
├── docker-compose.yml             # Local development
├── Makefile                       # Developer commands
├── .env.example                   # Environment variable template
├── .gitignore
└── README.md                      # Quick start guide
```

---

## 5. CI/CD Pipeline

### 5.1 Overview

```
 PR Created/Updated              Merged to main
       │                              │
       ▼                              ▼
 ┌───────────┐                 ┌───────────────┐
 │ ci.yml     │                │ deploy-prod.yml│
 │            │                │               │
 │ - Lint Go  │                │ - Build Go    │
 │ - Test Go  │                │ - Push Docker │
 │ - Lint TS  │                │ - Deploy to   │
 │ - Build TS │                │   Render prod │
 └─────┬─────┘                └───────────────┘
       │
       ▼
 ┌─────────────────┐
 │ deploy-stg.yml   │
 │                  │
 │ - Deploy backend │
 │   to Render stg  │
 │ - Vercel auto-   │
 │   creates preview│
 └──────────────────┘
```

### 5.2 Environments

**Staging** (triggered on Pull Request):
- Frontend: Vercel Preview Deployment — auto-creates a unique URL per PR (e.g., `wallet-agent-git-pr-5-username.vercel.app`)
- Backend: Render staging service — triggered via deploy hook from GitHub Actions
- Network: Sepolia testnet

**Production** (triggered on merge to `main`):
- Frontend: Vercel Production — deploys to `wallet-agent.vercel.app`
- Backend: Render production service — auto-deploys from `main` branch
- Network: Sepolia testnet (same as staging for this learning project)

### 5.3 Required GitHub Secrets

| Secret             | Source                        | Purpose                    |
| ------------------- | ----------------------------- | -------------------------- |
| `RENDER_API_KEY`    | Render Dashboard > API Keys   | Trigger deploy hooks       |
| `RENDER_SERVICE_ID` | Render Dashboard > Service    | Identify backend service   |
| `RENDER_STG_HOOK`   | Render Dashboard > Deploy Hook| Staging deploy webhook URL |
| `VITE_API_URL`      | Your Render service URL       | Frontend -> Backend URL    |
| `GEMINI_API_KEY`    | Google AI Studio              | LLM API access             |
| `ALCHEMY_API_KEY`   | Alchemy Dashboard             | Ethereum RPC access        |

---

## 6. Component Breakdown

### 6.1 Frontend Components

**ChatPanel** (`frontend/src/components/ChatPanel.tsx`)
- Text input for natural language commands
- Message list displaying user messages and agent responses
- Loading state while agent processes
- Renders structured data (balances, tx hashes) as cards

**WalletInfo** (`frontend/src/components/WalletInfo.tsx`)
- "Connect Wallet" button using Wagmi
- Displays connected address (truncated), network name, ETH balance
- Shows server-side agent wallet address and balance

**TxHistory** (`frontend/src/components/TxHistory.tsx`)
- List of recent transactions (from agent or user wallet)
- Each row: tx hash (linked to Etherscan), from, to, value, status
- Auto-refreshes on new transactions

**Layout** (`frontend/src/components/Layout.tsx`)
- Header with project name and wallet connect button
- Two-column layout: left = chat, right = wallet info + tx history
- Responsive design with Tailwind CSS

### 6.2 Backend Packages

**cmd/server** — Application entry point
- Loads config from environment variables
- Initializes Ethereum client, AI agent, and HTTP server
- Graceful shutdown on SIGINT/SIGTERM

**internal/config** — Configuration management
- Reads from environment variables: `GEMINI_API_KEY`, `ALCHEMY_API_KEY`, `PORT`, etc.
- Validates required values at startup

**internal/api** — HTTP layer
- Router setup with chi
- CORS middleware for frontend cross-origin requests
- Request logging and panic recovery middleware
- Handlers for `/api/chat`, `/api/health`, `/api/wallet`, `/api/tx/:hash`

**internal/agent** — AI agent core
- Initializes LangChainGo agent with Gemini LLM
- Registers blockchain tools
- System prompt instructs the agent about its capabilities
- Manages conversation context per session

**internal/tools** — Blockchain tool implementations
- Each tool implements the LangChainGo `Tool` interface
- Tools wrap go-ethereum calls into agent-friendly functions
- Return structured JSON results

**internal/blockchain** — Ethereum client and wallet
- Wraps go-ethereum's `ethclient` for RPC calls
- In-memory wallet manager for server-side key management
- Helper functions for unit conversion (Wei <-> ETH)

### 6.3 Smart Contract

**SimpleStorage.sol** — A minimal Solidity contract for learning:
```solidity
// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract SimpleStorage {
    uint256 private value;

    event ValueChanged(uint256 newValue);

    function store(uint256 _value) public {
        value = _value;
        emit ValueChanged(_value);
    }

    function retrieve() public view returns (uint256) {
        return value;
    }
}
```

---

## 7. API Design

### 7.1 Endpoints

#### `POST /api/chat`

Chat with the AI agent. The agent can call blockchain tools to fulfill requests.

```json
// Request
{
  "message": "What's the balance of 0x742d35Cc6634C0532925a3b844Bc9e7595f2bD18?",
  "session_id": "user-session-123"
}

// Response
{
  "reply": "The balance of 0x742d...bD18 is 1.5 ETH on Sepolia testnet.",
  "data": {
    "type": "balance",
    "address": "0x742d35Cc6634C0532925a3b844Bc9e7595f2bD18",
    "balance": "1.5",
    "unit": "ETH"
  }
}
```

#### `GET /api/health`

Health check endpoint for monitoring and CI/CD.

```json
// Response
{
  "status": "ok",
  "chain": "sepolia",
  "chain_id": 11155111,
  "latest_block": 12345678,
  "agent_ready": true
}
```

#### `GET /api/wallet`

Get the server-side agent wallet info.

```json
// Response
{
  "address": "0x...",
  "balance": "0.5",
  "unit": "ETH",
  "network": "sepolia"
}
```

#### `POST /api/wallet/create`

Create a new server-side wallet for the agent.

```json
// Response
{
  "address": "0x...",
  "message": "New wallet created. Fund it with Sepolia ETH from the faucet."
}
```

#### `GET /api/tx/:hash`

Get transaction details by hash.

```json
// Response
{
  "hash": "0x...",
  "from": "0x...",
  "to": "0x...",
  "value": "0.01",
  "unit": "ETH",
  "status": "confirmed",
  "block_number": 12345678,
  "gas_used": "21000"
}
```

---

## 8. Setup & Deployment

### 8.1 Prerequisites

- **Go 1.23+**: [https://go.dev/dl/](https://go.dev/dl/)
- **Node.js 20+**: [https://nodejs.org/](https://nodejs.org/)
- **Docker**: [https://www.docker.com/](https://www.docker.com/)
- **MetaMask**: Browser extension for wallet interaction

### 8.2 Free Account Setup

1. **GitHub**: Create a new public repository `wallet_agent`
2. **MetaMask**: Install extension, create wallet, switch to Sepolia network
3. **Sepolia Faucet**: Get free test ETH from [https://sepoliafaucet.com/](https://sepoliafaucet.com/)
4. **Alchemy**: Sign up at [https://www.alchemy.com/](https://www.alchemy.com/), create a Sepolia app, copy the API key
5. **Google AI Studio**: Get a Gemini API key from [https://ai.google.dev/](https://ai.google.dev/)
6. **Vercel**: Sign up at [https://vercel.com/](https://vercel.com/), import the GitHub repo, set root directory to `frontend/`
7. **Render**: Sign up at [https://render.com/](https://render.com/), create a new Web Service pointing to the GitHub repo with `backend/Dockerfile`

### 8.3 Local Development

```bash
# 1. Clone the repository
git clone https://github.com/YOUR_USERNAME/wallet_agent.git
cd wallet_agent

# 2. Set up environment variables
cp .env.example .env
# Edit .env and fill in your API keys

# 3. Install dependencies
make setup

# 4. Run everything
make dev
# Frontend: http://localhost:5173
# Backend:  http://localhost:8080
```

### 8.4 Environment Variables

| Variable           | Required | Description                            | Example                                |
| ------------------- | -------- | -------------------------------------- | -------------------------------------- |
| `PORT`              | No       | Backend server port (default: 8080)    | `8080`                                 |
| `GEMINI_API_KEY`    | Yes      | Google Gemini API key                  | `AIza...`                              |
| `ALCHEMY_API_KEY`   | Yes      | Alchemy API key for Sepolia RPC        | `abc123...`                            |
| `ALCHEMY_RPC_URL`   | No       | Full RPC URL (overrides API key)       | `https://eth-sepolia.g.alchemy.com/v2/...` |
| `CORS_ORIGIN`       | No       | Allowed CORS origin (default: `*`)     | `https://wallet-agent.vercel.app`      |
| `LOG_LEVEL`         | No       | Log verbosity (default: `info`)        | `debug`                                |

---

## 9. Implementation Roadmap

### Phase 1: Foundation (Days 1-2)

**Goal**: Get a running frontend + backend with CI/CD pipeline.

- [ ] Initialize Go module and project structure
- [ ] Create React + Vite + TypeScript + Tailwind CSS frontend
- [ ] Set up basic Go HTTP server with `/api/health`
- [ ] Create `Makefile`, `docker-compose.yml`, `.env.example`
- [ ] Set up GitHub Actions CI workflow (lint + test + build)
- [ ] Connect Vercel and Render for automatic deploys

### Phase 2: Blockchain Basics (Days 3-4)

**Goal**: Understand and implement wallet operations.

- [ ] Implement Ethereum RPC client wrapper (`internal/blockchain/client.go`)
- [ ] Implement wallet creation and key management (`internal/blockchain/wallet.go`)
- [ ] Implement `get_balance` and `get_gas_price` tools
- [ ] Add MetaMask connection to frontend via Wagmi
- [ ] Display connected wallet info and balance in UI

### Phase 3: AI Agent (Days 5-6)

**Goal**: Wire up the LLM agent with blockchain tools.

- [ ] Set up LangChainGo agent with Gemini LLM
- [ ] Register blockchain tools with the agent
- [ ] Implement `POST /api/chat` endpoint
- [ ] Build chat UI panel in frontend
- [ ] Test end-to-end: user asks question -> agent calls tool -> response

### Phase 4: Transactions (Days 7-8)

**Goal**: Learn the full transaction lifecycle.

- [ ] Implement `send_eth` tool (server-side signing)
- [ ] Implement `get_tx_status` tool
- [ ] Add transaction history display to frontend
- [ ] Test full flow: "Send 0.01 ETH to 0x..." through the agent

### Phase 5: Smart Contracts (Days 9-10)

**Goal**: Deploy and interact with contracts via the agent.

- [ ] Write and compile `SimpleStorage.sol`
- [ ] Implement `deploy_contract` tool
- [ ] Implement `call_contract` tool
- [ ] Add contract interaction section in UI

### Phase 6: Polish & Ship (Days 11-12)

**Goal**: Production-ready MVP on GitHub.

- [ ] Finalize staging/production deploy workflows
- [ ] Add error handling and rate limiting
- [ ] Write comprehensive README
- [ ] Push to GitHub, verify full CI/CD pipeline end-to-end

---

## 10. Glossary

| Term                | Definition                                                                 |
| ------------------- | -------------------------------------------------------------------------- |
| **dApp**            | Decentralized Application — a web app that interacts with a blockchain     |
| **Wallet**          | Software that manages private keys and signs transactions                  |
| **Private Key**     | Secret 256-bit number that controls an Ethereum address                    |
| **Transaction (Tx)**| A signed message sent to the blockchain to transfer value or call contracts|
| **Gas**             | Fee paid to validators for processing transactions (paid in ETH)           |
| **Wei**             | Smallest unit of ETH (1 ETH = 10^18 Wei)                                  |
| **RPC**             | Remote Procedure Call — protocol for communicating with Ethereum nodes     |
| **Testnet**         | A blockchain network for testing (free tokens, no real value)              |
| **Sepolia**         | The primary Ethereum testnet (replaced Goerli in 2024)                     |
| **Smart Contract**  | Code deployed on the blockchain that executes automatically                |
| **ABI**             | Application Binary Interface — describes a contract's functions            |
| **MetaMask**        | Popular browser-extension wallet for Ethereum                              |
| **Wagmi**           | React hooks library for Ethereum wallet interactions                       |
| **LangChain**       | Framework for building LLM-powered applications with tool use              |
| **ReAct**           | Reasoning + Acting pattern — LLM reasons then calls tools iteratively      |
