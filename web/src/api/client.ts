import type { ErrorResponse } from '../types/api'

const DEFAULT_TIMEOUT_MS = 10000
const GET_RETRY_COUNT = 2

export class ApiError extends Error {
  status: number
  code: string

  constructor(message: string, status: number, code = 'HTTP_ERROR') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms))

async function parseJsonSafe<T>(response: Response): Promise<T | undefined> {
  const text = await response.text()
  if (!text.trim()) {
    return undefined
  }
  return JSON.parse(text) as T
}

function buildQuery(query?: Record<string, unknown>): string {
  if (!query) {
    return ''
  }
  const params = new URLSearchParams()
  Object.entries(query).forEach(([key, value]) => {
    if ((typeof value === 'string' || typeof value === 'number') && `${value}`.trim() !== '') {
      params.set(key, String(value))
    }
  })
  const encoded = params.toString()
  return encoded ? `?${encoded}` : ''
}

export async function request<T>(
  method: 'GET' | 'POST',
  path: string,
  options?: { body?: unknown; query?: Record<string, unknown> },
): Promise<T> {
  const retryCount = method === 'GET' ? GET_RETRY_COUNT : 0
  const url = `${path}${buildQuery(options?.query)}`
  for (let attempt = 0; attempt <= retryCount; attempt += 1) {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), DEFAULT_TIMEOUT_MS)
    try {
      const response = await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: options?.body ? JSON.stringify(options.body) : undefined,
        signal: controller.signal,
      })
      if (!response.ok) {
        const payload = await parseJsonSafe<ErrorResponse>(response)
        throw new ApiError(payload?.message ?? response.statusText, response.status, payload?.code)
      }
      const payload = await parseJsonSafe<T>(response)
      return payload as T
    } catch (error) {
      if (attempt === retryCount) {
        if (error instanceof ApiError) {
          throw error
        }
        if (error instanceof Error && error.name === 'AbortError') {
          throw new ApiError('Request timeout', 408, 'TIMEOUT')
        }
        throw new ApiError(error instanceof Error ? error.message : 'Network error', 0, 'NETWORK_ERROR')
      }
      await sleep(250 * (attempt + 1))
    } finally {
      clearTimeout(timeout)
    }
  }
  throw new ApiError('Unexpected request error', 500)
}
