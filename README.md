# Wallet Agent

**AI-Powered Blockchain Wallet dApp** — A full-stack learning project combining an AI agent with Ethereum blockchain interactions.

A Go backend runs an AI agent (LangChainGo + Google Gemini) that can create wallets, check balances, send ETH, and deploy smart contracts on the Sepolia testnet. A React frontend provides a chat UI and wallet dashboard.

---

## Quick Start

### Prerequisites

- [Go 1.23+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [MetaMask](https://metamask.io/) browser extension (optional, for client-side wallet)

### 1. Clone and set up

```bash
git clone https://github.com/YOUR_USERNAME/wallet_agent.git
cd wallet_agent
cp .env.example .env
```

### 2. Get free API keys

| Service | URL | What for |
|---------|-----|----------|
| Google Gemini | https://ai.google.dev/ | AI agent LLM (1,500 req/day free) |
| Alchemy | https://www.alchemy.com/ | Ethereum Sepolia RPC (free tier) |
| Sepolia Faucet | https://sepoliafaucet.com/ | Get free test ETH |

Edit `.env` and add your keys:
```
GEMINI_API_KEY=your_key_here
ALCHEMY_API_KEY=your_key_here
```

### 3. Install dependencies

```bash
make setup
```

### 4. Run locally

```bash
make dev
```

- Frontend: http://localhost:5173
- Backend: http://localhost:8080
- Health check: http://localhost:8080/api/health

### Alternative: Docker

```bash
docker compose up --build
```

---

## Project Structure

```
wallet_agent/
├── docs/DESIGN.md          # Full design document
├── frontend/               # React + Vite + TypeScript + Tailwind
├── backend/                # Go + chi + LangChainGo + go-ethereum
├── contracts/              # Solidity smart contracts
├── .github/workflows/      # CI/CD pipelines
├── docker-compose.yml      # Local dev environment
├── Makefile                # Developer commands
└── .env.example            # Environment variable template
```

See [docs/DESIGN.md](docs/DESIGN.md) for the complete architecture, data flows, and implementation roadmap.

---

## Architecture

```
Browser (React + MetaMask)
    │
    ├── REST API ──► Go Backend (Render)
    │                  ├── AI Agent (LangChainGo)
    │                  │     └── Gemini LLM
    │                  └── Blockchain Tools
    │                        └── go-ethereum
    │
    └── JSON-RPC ──► Alchemy ──► Sepolia Testnet
```

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/health` | Health check with chain info |
| `POST` | `/api/chat` | Chat with the AI agent |
| `GET` | `/api/wallet` | Get agent wallet info |
| `POST` | `/api/wallet/create` | Create a new agent wallet |
| `GET` | `/api/tx/:hash` | Get transaction details |

---

## CI/CD

| Trigger | Frontend | Backend |
|---------|----------|---------|
| **PR opened** | Vercel preview deploy (auto) | Render staging via webhook |
| **Merged to main** | Vercel production deploy (auto) | Render production deploy |
| **Every PR** | Lint + Build (GitHub Actions) | Lint + Test + Build (GitHub Actions) |

---

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | React 18, Vite, TypeScript, Tailwind CSS |
| Wallet SDK | Wagmi v2, viem |
| Backend | Go 1.23+, chi router |
| AI Agent | LangChainGo, Google Gemini |
| Blockchain | go-ethereum, Sepolia testnet |
| CI/CD | GitHub Actions |
| Hosting | Vercel (frontend), Render (backend) |

---

## Development Commands

```bash
make help           # Show all commands
make setup          # Install all dependencies
make dev            # Start frontend + backend
make dev-backend    # Start only Go backend
make dev-frontend   # Start only React frontend
make build          # Build both for production
make test           # Run Go tests
make lint           # Run all linters
make docker-up      # Start with Docker Compose
make docker-down    # Stop Docker Compose
make clean          # Remove build artifacts
```

---

## License

MIT
