import { useCallback, useState } from 'react'
import { getSessionById, querySessions } from '../api/sessions'
import { KeyValueBlock } from '../components/KeyValueBlock'
import type { AggregatedSession, SessionQuery } from '../types/api'

const INITIAL_QUERY: SessionQuery = {
  page: 1,
  pageSize: 20,
}

export function SessionsPage() {
  const [query, setQuery] = useState<SessionQuery>(INITIAL_QUERY)
  const [rows, setRows] = useState<AggregatedSession[]>([])
  const [detail, setDetail] = useState<AggregatedSession | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const fetchRows = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const resp = await querySessions(query)
      setRows(resp)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Query sessions failed')
    } finally {
      setLoading(false)
    }
  }, [query])

  const viewDetail = useCallback(async (id: string) => {
    setError('')
    try {
      const resp = await getSessionById(id)
      setDetail(resp)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Get session detail failed')
    }
  }, [])

  return (
    <div className="grid">
      <section className="panel">
        <h2>Session Filters</h2>
        <div className="row">
          <label>
            App Name
            <input value={query.appName ?? ''} onChange={(e) => setQuery((prev) => ({ ...prev, appName: e.target.value }))} />
          </label>
          <label>
            Host
            <input value={query.host ?? ''} onChange={(e) => setQuery((prev) => ({ ...prev, host: e.target.value }))} />
          </label>
          <label>
            Keyword
            <input value={query.keyword ?? ''} onChange={(e) => setQuery((prev) => ({ ...prev, keyword: e.target.value }))} />
          </label>
          <label>
            PID
            <input
              type="number"
              value={query.pid ?? ''}
              onChange={(e) => setQuery((prev) => ({ ...prev, pid: Number(e.target.value) || undefined }))}
            />
          </label>
          <label>
            Status Code
            <input
              type="number"
              value={query.statusCode ?? ''}
              onChange={(e) => setQuery((prev) => ({ ...prev, statusCode: Number(e.target.value) || undefined }))}
            />
          </label>
          <label>
            Page
            <input type="number" min={1} value={query.page ?? 1} onChange={(e) => setQuery((prev) => ({ ...prev, page: Number(e.target.value) || 1 }))} />
          </label>
          <label>
            Page Size
            <input
              type="number"
              min={1}
              max={200}
              value={query.pageSize ?? 20}
              onChange={(e) => setQuery((prev) => ({ ...prev, pageSize: Number(e.target.value) || 20 }))}
            />
          </label>
        </div>
        <div className="row">
          <button type="button" className="primary" onClick={fetchRows} disabled={loading}>
            {loading ? 'Loading...' : 'Search'}
          </button>
        </div>
        {error ? <div className="status-error small">{error}</div> : null}
      </section>

      <section className="panel">
        <h2>Session List</h2>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>UpdatedAt</th>
                <th>App</th>
                <th>Method</th>
                <th>Host</th>
                <th>Status</th>
                <th>Latency(ms)</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((row) => (
                <tr key={row.id} onClick={() => void viewDetail(row.id)}>
                  <td className="mono">{row.id}</td>
                  <td>{row.updatedAt}</td>
                  <td>{row.processName}</td>
                  <td>{row.method}</td>
                  <td>{row.host}</td>
                  <td>{row.statusCode}</td>
                  <td>{row.latencyMs}</td>
                </tr>
              ))}
              {rows.length === 0 ? (
                <tr>
                  <td colSpan={7} className="small">
                    No data
                  </td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      </section>

      {detail ? (
        <section className="grid two-col">
          <div className="panel">
            <h3>Session Detail</h3>
            <div className="small">URL: {detail.url}</div>
            <div className="small">Error: {detail.error || 'none'}</div>
            <div className="small">Request Body</div>
            <pre className="mono">{detail.requestBody || '<empty>'}</pre>
            <div className="small">Response Body</div>
            <pre className="mono">{detail.responseBody || '<empty>'}</pre>
          </div>
          <KeyValueBlock title="Request Headers" data={detail.requestHeaders ?? {}} />
          <KeyValueBlock title="Response Headers" data={detail.responseHeaders ?? {}} />
        </section>
      ) : null}
    </div>
  )
}
