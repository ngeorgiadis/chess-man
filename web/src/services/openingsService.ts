import { apiGet } from './apiClient'
import type { Line, Opening } from './types'

export function listOpenings(): Promise<Opening[]> {
  return apiGet<Opening[]>('/api/v1/openings')
}

export function listLinesByOpening(openingID: string): Promise<Line[]> {
  return apiGet<Line[]>(`/api/v1/openings/${encodeURIComponent(openingID)}/lines`)
}

