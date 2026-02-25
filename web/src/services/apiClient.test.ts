import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiClientError, apiGet, apiPost } from './apiClient'

describe('apiClient', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('apiGet returns result on success envelope', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: true,
      json: async () => ({ success: true, result: { id: '1' } }),
    } as Response)

    const result = await apiGet<{ id: string }>('/api/test')
    expect(result.id).toBe('1')
  })

  it('apiPost throws ApiClientError when request fails', async () => {
    vi.spyOn(globalThis, 'fetch').mockResolvedValue({
      ok: false,
      json: async () => ({ success: false, error: { errorCode: 'bad', errorMessage: 'boom' } }),
    } as Response)

    await expect(apiPost('/api/test', { foo: 'bar' })).rejects.toBeInstanceOf(ApiClientError)
  })
})

