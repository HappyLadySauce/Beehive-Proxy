import { request } from './client'
import type {
  Metrics,
  StartCaptureRequest,
  StartCaptureResponse,
  StopCaptureRequest,
  StopCaptureResponse,
} from '../types/api'

export function startCapture(payload: StartCaptureRequest) {
  return request<StartCaptureResponse>('POST', '/v1/capture/start', { body: payload })
}

export function stopCapture(payload: StopCaptureRequest) {
  return request<StopCaptureResponse>('POST', '/v1/capture/stop', { body: payload })
}

export function getMetrics() {
  return request<Metrics>('GET', '/v1/metrics')
}

export function getHealth() {
  return request<{ status: string }>('GET', '/healthz')
}
