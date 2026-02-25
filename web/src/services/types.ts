export interface ApiErrorPayload {
  errorCode?: string
  errorMessage: string
}

export interface ApiEnvelope<T> {
  success: boolean
  result?: T
  error?: ApiErrorPayload
}

export interface Opening {
  id: string
  name: string
  ecoCode: string
  side: 'white' | 'black'
  firstMoveSan: string
  description: string
}

export interface Line {
  id: string
  openingId: string
  name: string
  movesSan: string[]
  startFen: string
}

export interface TrainingSession {
  id: string
  userId: string
  lineId: string
  mode: string
  startedAt: string
  finishedAt?: string
}

export interface TrainingAttempt {
  id: string
  sessionId: string
  plyIndex: number
  expectedMove: string
  playedMove: string
  isCorrect: boolean
  createdAt: string
}

export interface ProgressSummary {
  totalLines: number
  dueLines: number
  attempts: number
  correct: number
  accuracy: number
}

export interface LineProgressItem {
  lineId: string
  lineName: string
  openingId: string
  openingName: string
  attempts: number
  correct: number
  accuracy: number
  nextReviewAt: string
  isDue: boolean
}

export interface RecentAttemptItem {
  attemptId: string
  sessionId: string
  lineId: string
  lineName: string
  playedMove: string
  expectedMove: string
  isCorrect: boolean
  createdAt: string
}

export interface ProgressDashboard {
  summary: ProgressSummary
  lines: LineProgressItem[]
  dueLines: LineProgressItem[]
  weakestLines: LineProgressItem[]
  recentAttempts: RecentAttemptItem[]
}
