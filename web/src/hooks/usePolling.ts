import { useEffect, useState } from 'react'

export function usePolling<T>(
  fetcher: () => Promise<T>,
  intervalMs: number,
  immediate = true,
) {
  const [data, setData] = useState<T | null>(null)
  const [loading, setLoading] = useState<boolean>(immediate)
  const [error, setError] = useState<string>('')

  useEffect(() => {
    let mounted = true
    let timer: number | undefined
    const run = async () => {
      try {
        setLoading(true)
        const result = await fetcher()
        if (!mounted) {
          return
        }
        setData(result)
        setError('')
      } catch (err) {
        if (!mounted) {
          return
        }
        setError(err instanceof Error ? err.message : 'Polling failed')
      } finally {
        if (mounted) {
          setLoading(false)
          timer = window.setTimeout(run, intervalMs)
        }
      }
    }
    if (immediate) {
      void run()
    } else {
      timer = window.setTimeout(run, intervalMs)
    }
    return () => {
      mounted = false
      if (timer) {
        window.clearTimeout(timer)
      }
    }
  }, [fetcher, intervalMs, immediate])

  return { data, loading, error }
}
