export interface ErrorResponse {
  code: string
  message: string
}

export interface StartCaptureRequest {
  processFilters: string[]
  hostFilters: string[]
  ports: number[]
  decryptHttps: boolean
  maxBodyBytes: number
}

export interface StartCaptureResponse {
  captureId: string
  startedAt: string
}

export interface StopCaptureRequest {
  captureId: string
}

export interface StopCaptureResponse {
  status: string
}

export interface SessionQuery {
  pid?: number
  appName?: string
  host?: string
  statusCode?: number
  keyword?: string
  fromTs?: string
  toTs?: string
  page?: number
  pageSize?: number
}

export interface AggregatedSession {
  id: string
  streamKey: string
  createdAt: string
  updatedAt: string
  pid: number
  processName: string
  method: string
  url: string
  host: string
  statusCode: number
  requestHeaders: Record<string, string>
  responseHeaders: Record<string, string>
  requestBody: string
  responseBody: string
  latencyMs: number
  error: string
}

export interface Metrics {
  queueLen: number
  published: number
  dropped: number
}

export interface RealtimeEvent {
  type: string
  streamKey: string
  connection?: string
  timestamp: string
  pid: number
  processName: string
  method: string
  url: string
  host: string
  statusCode: number
  latencyMs: number
  errorMessage?: string
}
