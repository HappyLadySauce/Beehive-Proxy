import { request } from './client'
import type { AggregatedSession, SessionQuery } from '../types/api'

export function querySessions(query: SessionQuery) {
  return request<AggregatedSession[]>('GET', '/v1/sessions', { query: query as Record<string, unknown> })
}

export function getSessionById(id: string) {
  return request<AggregatedSession>('GET', `/v1/sessions/${encodeURIComponent(id)}`)
}
