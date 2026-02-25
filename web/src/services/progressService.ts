import { apiGet } from './apiClient'
import type { ProgressDashboard } from './types'

export function getProgressDashboard(): Promise<ProgressDashboard> {
  return apiGet<ProgressDashboard>('/api/v1/progress')
}

