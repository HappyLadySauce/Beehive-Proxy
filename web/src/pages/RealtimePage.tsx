import { useRealtimeFeed } from '../hooks/useRealtimeFeed'

export function RealtimePage() {
  const { transport, latest, events, error } = useRealtimeFeed()

  return (
    <div className="grid">
      <section className="panel">
        <h2>Realtime Transport</h2>
        <div className={transport === 'sse' ? 'status-ok' : 'small'}>
          Current mode: {transport.toUpperCase()}
        </div>
        {error ? <div className="status-error small">Last error: {error}</div> : null}
      </section>

      <section className="panel">
        <h2>Latest Event</h2>
        {latest ? (
          <div className="small">
            [{latest.transport}] {latest.event.timestamp} | {latest.event.method} {latest.event.url} | status=
            {latest.event.statusCode} | latency={latest.event.latencyMs}ms
          </div>
        ) : (
          <div className="small">Waiting for events...</div>
        )}
      </section>

      <section className="panel">
        <h2>Event Timeline</h2>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>At</th>
                <th>Transport</th>
                <th>Type</th>
                <th>Process</th>
                <th>Method</th>
                <th>URL</th>
                <th>Status</th>
                <th>Latency</th>
              </tr>
            </thead>
            <tbody>
              {events.map((item, index) => (
                <tr key={`${item.at}-${index}`}>
                  <td>{item.at}</td>
                  <td>{item.transport}</td>
                  <td>{item.event.type}</td>
                  <td>{item.event.processName}</td>
                  <td>{item.event.method}</td>
                  <td className="mono">{item.event.url}</td>
                  <td>{item.event.statusCode}</td>
                  <td>{item.event.latencyMs}ms</td>
                </tr>
              ))}
              {events.length === 0 ? (
                <tr>
                  <td colSpan={8} className="small">
                    No events yet
                  </td>
                </tr>
              ) : null}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  )
}
