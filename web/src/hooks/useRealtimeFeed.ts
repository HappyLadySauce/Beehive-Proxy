import { useEffect, useMemo, useState } from 'react'
import { pollingSnapshot, subscribeSSE } from '../api/realtime'
import type { RealtimeSnapshot, RealtimeTransport } from '../api/realtime'

const MAX_EVENTS = 100

export function useRealtimeFeed() {
  const [transport, setTransport] = useState<RealtimeTransport>('sse')
  const [events, setEvents] = useState<RealtimeSnapshot[]>([])
  const [error, setError] = useState<string>('')

  useEffect(() => {
    let mounted = true
    let stopSSE = () => {}
    let timer: number | undefined

    const appendEvent = (snapshot: RealtimeSnapshot) => {
      setEvents((prev) => [snapshot, ...prev].slice(0, MAX_EVENTS))
    }

    const beginPolling = () => {
      setTransport('polling')
      const loop = async () => {
        try {
          const snapshot = await pollingSnapshot()
          if (!mounted) {
            return
          }
          appendEvent(snapshot)
          setError('')
        } catch (err) {
          if (mounted) {
            setError(err instanceof Error ? err.message : 'Polling failed')
          }
        } finally {
          if (mounted) {
            timer = window.setTimeout(loop, 2000)
          }
        }
      }
      void loop()
    }

    stopSSE = subscribeSSE(
      (event) => {
        if (!mounted) {
          return
        }
        setTransport('sse')
        setError('')
        appendEvent({ at: new Date().toISOString(), transport: 'sse', event })
      },
      (err) => {
        if (!mounted) {
          return
        }
        setError(err.message)
        beginPolling()
      },
    )

    return () => {
      mounted = false
      stopSSE()
      if (timer) {
        window.clearTimeout(timer)
      }
    }
  }, [])

  const latest = useMemo(() => events[0], [events])
  return { transport, events, latest, error }
}
