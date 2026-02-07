import Layout from './components/Layout'
import ChatPanel from './components/ChatPanel'
import WalletInfo from './components/WalletInfo'
import TxHistory from './components/TxHistory'

function App() {
  return (
    <Layout>
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 p-6 h-[calc(100vh-4rem)]">
        {/* Left: Chat Panel (takes 2/3 on large screens) */}
        <div className="lg:col-span-2 flex flex-col">
          <ChatPanel />
        </div>

        {/* Right: Wallet Info + Tx History (takes 1/3 on large screens) */}
        <div className="flex flex-col gap-6 overflow-y-auto">
          <WalletInfo />
          <TxHistory />
        </div>
      </div>
    </Layout>
  )
}

export default App
