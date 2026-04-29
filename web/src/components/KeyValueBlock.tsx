export function KeyValueBlock({ title, data }: { title: string; data: Record<string, string> }) {
  const entries = Object.entries(data || {})
  return (
    <div className="panel">
      <h3>{title}</h3>
      {entries.length === 0 ? (
        <div className="small">No data</div>
      ) : (
        entries.map(([key, value]) => (
          <div key={key} className="small">
            <strong>{key}:</strong> {value}
          </div>
        ))
      )}
    </div>
  )
}
