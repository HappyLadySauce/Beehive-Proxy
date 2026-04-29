import type { RealtimeEvent } from '../types/api'
import { ApiError } from './client'
import { getMetrics } from './control'
import { querySessions } from './sessions'

export type RealtimeTransport = 'sse' | 'polling'

export interface RealtimeSnapshot {
  at: string
  transport: RealtimeTransport
  event: RealtimeEvent
}

export function subscribeSSE(onMessage: (event: RealtimeEvent) => void, onError: (error: Error) => void) {
  const source = new EventSource('/v1/stream/events')
  source.onmessage = (rawEvent) => {
    try {
      const parsed = JSON.parse(rawEvent.data) as RealtimeEvent
      onMessage(parsed)
    } catch (error) {
      onError(new Error(error instanceof Error ? error.message : 'Invalid SSE payload'))
    }
  }
  source.onerror = () => {
    onError(new ApiError('SSE channel unavailable', 0, 'SSE_UNAVAILABLE'))
    source.close()
  }
  return () => source.close()
}

export async function pollingSnapshot(): Promise<RealtimeSnapshot> {
  const [metrics, sessions] = await Promise.all([
    getMetrics(),
    querySessions({ page: 1, pageSize: 1 }),
  ])
  const latest = sessions[0]
  return {
    at: new Date().toISOString(),
    transport: 'polling',
    event: {
      type: latest?.error ? 'error' : 'response',
      streamKey: latest?.streamKey ?? 'no-session',
      timestamp: latest?.updatedAt ?? new Date().toISOString(),
      pid: latest?.pid ?? 0,
      processName: latest?.processName ?? 'N/A',
      method: latest?.method ?? 'N/A',
      url: latest?.url ?? 'N/A',
      host: latest?.host ?? 'N/A',
      statusCode: latest?.statusCode ?? 0,
      latencyMs: latest?.latencyMs ?? 0,
      errorMessage: latest?.error,
      connection: `queue=${metrics.queueLen}, published=${metrics.published}, dropped=${metrics.dropped}`,
    },
  }
}
