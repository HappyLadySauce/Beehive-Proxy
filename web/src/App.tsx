import { useMemo, useState } from 'react'
import './App.css'
import { ControlPage } from './pages/ControlPage'
import { RealtimePage } from './pages/RealtimePage'
import { SessionsPage } from './pages/SessionsPage'

type TabKey = 'control' | 'sessions' | 'realtime'

const TAB_ITEMS: Array<{ key: TabKey; label: string }> = [
  { key: 'control', label: 'Control' },
  { key: 'sessions', label: 'Sessions' },
  { key: 'realtime', label: 'Realtime' },
]

function App() {
  const [activeTab, setActiveTab] = useState<TabKey>('control')
  const tabContent = useMemo(() => {
    if (activeTab === 'control') {
      return <ControlPage />
    }
    if (activeTab === 'sessions') {
      return <SessionsPage />
    }
    return <RealtimePage />
  }, [activeTab])
  return (
    <div className="app-shell">
      <header className="app-header">
        <h1>Beehive Proxy Console</h1>
        <p>Capture control, session inspection, and realtime monitoring</p>
      </header>
      <nav className="tabs" aria-label="Page tabs">
        {TAB_ITEMS.map((tab) => (
          <button
            key={tab.key}
            type="button"
            className={tab.key === activeTab ? 'tab active' : 'tab'}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label}
          </button>
        ))}
      </nav>
      <main className="app-content">{tabContent}</main>
    </div>
  )
}

export default App
