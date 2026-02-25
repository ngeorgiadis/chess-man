import { afterEach, describe, expect, it, vi } from 'vitest'

import { createTrainingAttempt, createTrainingSession } from './trainingService'

describe('trainingService', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('createTrainingSession posts to session endpoint', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ success: true, result: { id: 'sess_1' } }),
    } as Response)

    await createTrainingSession({ lineId: 'sicilian-open-main', mode: 'guided' })
    expect(fetchSpy).toHaveBeenCalledWith('/api/v1/training/sessions', expect.anything())
  })

  it('createTrainingAttempt posts to attempts endpoint', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ success: true, result: { id: 'att_1' } }),
    } as Response)

    await createTrainingAttempt('sess_1', { plyIndex: 0, playedMoveSan: 'e4' })
    expect(fetchSpy).toHaveBeenCalledWith('/api/v1/training/sessions/sess_1/attempts', expect.anything())
  })
})

