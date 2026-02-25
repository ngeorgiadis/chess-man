import { afterEach, describe, expect, it, vi } from 'vitest'

import { listLinesByOpening, listOpenings } from './openingsService'

describe('openingsService', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('listOpenings requests openings endpoint', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ success: true, result: [{ id: 'sicilian-defense', name: 'Sicilian Defense' }] }),
    } as Response)

    const result = await listOpenings()
    expect(result).toHaveLength(1)
    expect(fetchSpy).toHaveBeenCalledWith('/api/v1/openings', expect.anything())
  })

  it('listLinesByOpening encodes opening ID in URL', async () => {
    const fetchSpy = vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ success: true, result: [] }),
    } as Response)

    await listLinesByOpening('sicilian defense')
    expect(fetchSpy).toHaveBeenCalledWith('/api/v1/openings/sicilian%20defense/lines', expect.anything())
  })
})

