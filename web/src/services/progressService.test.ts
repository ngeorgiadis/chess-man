import { afterEach, describe, expect, it, vi } from 'vitest'

import { getProgressDashboard } from './progressService'

describe('progressService', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('gets progress dashboard from progress endpoint', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({
        success: true,
        result: {
          summary: { totalLines: 1, dueLines: 0, attempts: 1, correct: 1, accuracy: 1 },
          lines: [],
          dueLines: [],
          weakestLines: [],
          recentAttempts: [],
        },
      }),
    } as Response)

    const result = await getProgressDashboard()
    expect(result.summary.attempts).toBe(1)
    expect(fetchSpy).toHaveBeenCalledWith('/api/v1/progress', expect.anything())
  })
})

