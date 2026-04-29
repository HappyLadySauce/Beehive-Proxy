import { useCallback, useState } from 'react'
import { getHealth, getMetrics, startCapture, stopCapture } from '../api/control'
import { usePolling } from '../hooks/usePolling'
import type { StartCaptureRequest } from '../types/api'

const INITIAL_FORM: StartCaptureRequest = {
  processFilters: [],
  hostFilters: [],
  ports: [80, 443],
  decryptHttps: true,
  maxBodyBytes: 1_048_576,
}

const parseCsv = (raw: string) => raw.split(',').map((x) => x.trim()).filter(Boolean)

export function ControlPage() {
  const [form, setForm] = useState<StartCaptureRequest>(INITIAL_FORM)
  const [captureId, setCaptureId] = useState('')
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)

  const health = usePolling(getHealth, 5000)
  const metrics = usePolling(getMetrics, 2000)

  const onStart = useCallback(async () => {
    setBusy(true)
    setMessage('')
    try {
      const resp = await startCapture(form)
      setCaptureId(resp.captureId)
      setMessage(`Capture started: ${resp.captureId}`)
    } catch (err) {
      setMessage(err instanceof Error ? err.message : 'Start capture failed')
    } finally {
      setBusy(false)
    }
  }, [form])

  const onStop = useCallback(async () => {
    if (!captureId.trim()) {
      setMessage('Capture ID is required')
      return
    }
    setBusy(true)
    setMessage('')
    try {
      const resp = await stopCapture({ captureId })
      setMessage(`Capture ${resp.status}`)
    } catch (err) {
      setMessage(err instanceof Error ? err.message : 'Stop capture failed')
    } finally {
      setBusy(false)
    }
  }, [captureId])

  return (
    <div className="grid">
      <section className="panel">
        <h2>Service Health</h2>
        <div className={health.error ? 'status-error' : 'status-ok'}>
          {health.error ? `Unavailable: ${health.error}` : `Status: ${health.data?.status ?? 'loading'}`}
        </div>
        <div className="small">
          Metrics: queue={metrics.data?.queueLen ?? 0}, published={metrics.data?.published ?? 0}, dropped=
          {metrics.data?.dropped ?? 0}
        </div>
      </section>

      <section className="panel">
        <h2>Start Capture</h2>
        <div className="row">
          <label>
            Process Filters (CSV)
            <input
              value={form.processFilters.join(',')}
              onChange={(e) => setForm((prev) => ({ ...prev, processFilters: parseCsv(e.target.value) }))}
              placeholder="chrome.exe,code.exe"
            />
          </label>
          <label>
            Host Filters (CSV)
            <input
              value={form.hostFilters.join(',')}
              onChange={(e) => setForm((prev) => ({ ...prev, hostFilters: parseCsv(e.target.value) }))}
              placeholder="api.example.com"
            />
          </label>
          <label>
            Ports (CSV)
            <input
              value={form.ports.join(',')}
              onChange={(e) =>
                setForm((prev) => ({
                  ...prev,
                  ports: parseCsv(e.target.value).map((x) => Number(x)).filter((x) => Number.isFinite(x)),
                }))
              }
              placeholder="80,443"
            />
          </label>
          <label>
            Max Body Bytes
            <input
              type="number"
              min={1}
              value={form.maxBodyBytes}
              onChange={(e) => setForm((prev) => ({ ...prev, maxBodyBytes: Number(e.target.value) || 1 }))}
            />
          </label>
          <label>
            HTTPS Decrypt
            <select
              value={String(form.decryptHttps)}
              onChange={(e) => setForm((prev) => ({ ...prev, decryptHttps: e.target.value === 'true' }))}
            >
              <option value="true">true</option>
              <option value="false">false</option>
            </select>
          </label>
        </div>
        <div className="row">
          <button type="button" className="primary" onClick={onStart} disabled={busy}>
            Start Capture
          </button>
        </div>
      </section>

      <section className="panel">
        <h2>Stop Capture</h2>
        <div className="row">
          <label>
            Capture ID
            <input value={captureId} onChange={(e) => setCaptureId(e.target.value)} placeholder="uuid" />
          </label>
        </div>
        <div className="row">
          <button type="button" className="danger" onClick={onStop} disabled={busy}>
            Stop Capture
          </button>
        </div>
      </section>

      {message ? (
        <section className="panel">
          <strong>Result</strong>
          <div className="small">{message}</div>
        </section>
      ) : null}
    </div>
  )
}
