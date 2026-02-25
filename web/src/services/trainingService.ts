import { apiPost } from './apiClient'
import type { TrainingAttempt, TrainingSession } from './types'

interface CreateTrainingSessionRequest {
  lineId: string
  mode: string
}

interface CreateTrainingAttemptRequest {
  plyIndex: number
  playedMoveSan: string
}

export function createTrainingSession(payload: CreateTrainingSessionRequest): Promise<TrainingSession> {
  return apiPost<TrainingSession>('/api/v1/training/sessions', payload)
}

export function createTrainingAttempt(
  sessionID: string,
  payload: CreateTrainingAttemptRequest,
): Promise<TrainingAttempt> {
  return apiPost<TrainingAttempt>(`/api/v1/training/sessions/${encodeURIComponent(sessionID)}/attempts`, payload)
}

