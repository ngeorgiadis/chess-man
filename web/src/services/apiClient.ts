import type { ApiEnvelope } from './types'

export class ApiClientError extends Error {
  code?: string

  constructor(message: string, code?: string) {
    super(message)
    this.name = 'ApiClientError'
    this.code = code
  }
}

export async function apiGet<T>(path: string): Promise<T> {
  const response = await fetch(path, {
    method: 'GET',
    headers: {
      Accept: 'application/json',
    },
  })

  const payload = (await response.json()) as ApiEnvelope<T>

  if (!response.ok || !payload.success || payload.result === undefined) {
    throw new ApiClientError(payload.error?.errorMessage ?? 'Request failed', payload.error?.errorCode)
  }

  return payload.result
}

export async function apiPost<T>(path: string, body: unknown): Promise<T> {
  const response = await fetch(path, {
    method: 'POST',
    headers: {
      Accept: 'application/json',
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })

  const payload = (await response.json()) as ApiEnvelope<T>

  if (!response.ok || !payload.success || payload.result === undefined) {
    throw new ApiClientError(payload.error?.errorMessage ?? 'Request failed', payload.error?.errorCode)
  }

  return payload.result
}
