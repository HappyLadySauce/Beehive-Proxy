import { request } from './client'

describe('api client', () => {
  it('returns payload for successful request', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ status: 'ok' }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    )

    const result = await request<{ status: string }>('GET', '/healthz')
    expect(result.status).toBe('ok')
  })

  it('throws normalized error for backend failure', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ code: 'INTERNAL_ERROR', message: 'boom' }), {
          status: 500,
          headers: { 'Content-Type': 'application/json' },
        }),
      ),
    )

    await expect(request('POST', '/v1/capture/start', { body: {} })).rejects.toEqual(
      expect.objectContaining({
        code: 'INTERNAL_ERROR',
        status: 500,
      }),
    )
  })
})
