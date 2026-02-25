<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Chess } from 'chess.js'

import OpeningTreeCard from './components/workspace/OpeningTreeCard.vue'
import ProgressDashboardCard from './components/workspace/ProgressDashboardCard.vue'
import TrainingLoopCard from './components/workspace/TrainingLoopCard.vue'
import { ApiClientError } from './services/apiClient'
import { listLinesByOpening, listOpenings } from './services/openingsService'
import { getProgressDashboard } from './services/progressService'
import { createTrainingAttempt, createTrainingSession } from './services/trainingService'
import type {
  Line,
  Opening,
  ProgressDashboard,
  TrainingAttempt,
  TrainingSession,
} from './services/types'

const openings = ref<Opening[]>([])
const lines = ref<Line[]>([])
const selectedOpeningID = ref<string>('')
const selectedLineID = ref('')

const isLoadingOpenings = ref(false)
const isLoadingLines = ref(false)
const isSubmittingAttempt = ref(false)
const isStartingSession = ref(false)
const isLoadingProgress = ref(false)

const errorMessage = ref('')
const moveInput = ref('')
const activeMobileView = ref<'board' | 'setup' | 'progress'>('board')
const isFocusedTrainingView = ref(false)
const trainingSession = ref<TrainingSession | null>(null)
const latestAttempt = ref<TrainingAttempt | null>(null)
const currentPly = ref(0)
const progress = ref<ProgressDashboard | null>(null)
const boardRenderKey = ref(0)

const selectedOpening = computed(() =>
  openings.value.find((opening) => opening.id === selectedOpeningID.value),
)
const selectedLine = computed(() => lines.value.find((line) => line.id === selectedLineID.value) ?? null)
const totalPlies = computed(() => selectedLine.value?.movesSan.length ?? 0)
const isTrainingComplete = computed(() => totalPlies.value > 0 && currentPly.value >= totalPlies.value)
const hasActiveTrainingSession = computed(() => Boolean(trainingSession.value) && !isTrainingComplete.value)
const isTrainingMode = computed(() => hasActiveTrainingSession.value && isFocusedTrainingView.value)
const expectedCurrentMove = computed(() => {
  if (!selectedLine.value || isTrainingComplete.value) {
    return ''
  }
  return selectedLine.value.movesSan[currentPly.value] ?? ''
})
const overallAccuracy = computed(() => `${Math.round((progress.value?.summary.accuracy ?? 0) * 100)}%`)
const boardOrientation = computed<'white' | 'black'>(() =>
  selectedOpening.value?.side === 'black' ? 'black' : 'white',
)
const boardTurnColor = computed<'white' | 'black'>(() =>
  practiceChess.value.turn() === 'w' ? 'white' : 'black',
)
const userTurnColor = computed<'w' | 'b'>(() =>
  selectedOpening.value?.side === 'black' ? 'b' : 'w',
)
const boardUserColor = computed<'white' | 'black'>(() =>
  userTurnColor.value === 'w' ? 'white' : 'black',
)
const setupStep = computed<'choose_opening' | 'choose_line' | 'ready_to_start' | 'training'>(() => {
  if (!selectedOpening.value) {
    return 'choose_opening'
  }
  if (!selectedLine.value) {
    return 'choose_line'
  }
  if (!trainingSession.value) {
    return 'ready_to_start'
  }
  return 'training'
})
const setupMessage = computed(() => {
  if (setupStep.value === 'choose_opening') {
    return 'Step 1 of 3: Select an opening from the setup panel.'
  }
  if (setupStep.value === 'choose_line') {
    return 'Step 2 of 3: Select a line to train.'
  }
  if (setupStep.value === 'ready_to_start') {
    return 'Step 3 of 3: Start a session, then play moves on the board.'
  }
  return 'Session in progress. Play moves directly on the board.'
})

const practiceChess = computed(() => buildPracticePosition(selectedLine.value, currentPly.value))
const boardFen = computed(() => practiceChess.value.fen())
const canMoveOnBoard = computed(() =>
  Boolean(trainingSession.value)
  && !isTrainingComplete.value
  && practiceChess.value.turn() === userTurnColor.value,
)
const legalMovesByFrom = computed<Record<string, string[]>>(() => {
  if (!canMoveOnBoard.value) {
    return {}
  }

  const moves = practiceChess.value.moves({ verbose: true }) as Array<{ from: string, to: string }>
  const destinations: Record<string, string[]> = {}
  for (const move of moves) {
    if (!destinations[move.from]) {
      destinations[move.from] = []
    }
    destinations[move.from].push(move.to)
  }
  return destinations
})
const boardLastMove = computed<[string, string] | null>(() => {
  if (!selectedLine.value || currentPly.value <= 0) {
    return null
  }

  const previous = buildPracticePosition(selectedLine.value, currentPly.value - 1)
  const move = previous.move(selectedLine.value.movesSan[currentPly.value - 1], { sloppy: true } as any)
  if (!move) {
    return null
  }
  return [move.from, move.to]
})

async function loadOpenings() {
  isLoadingOpenings.value = true
  errorMessage.value = ''
  try {
    const data = await listOpenings()
    openings.value = data
    if (data.length > 0) {
      await selectOpening(data[0].id)
    } else {
      lines.value = []
    }
  } catch (error) {
    errorMessage.value = toErrorMessage(error)
  } finally {
    isLoadingOpenings.value = false
  }
  await refreshProgress()
}

async function selectOpening(openingID: string) {
  if (!openingID || openingID === selectedOpeningID.value) {
    return
  }
  selectedOpeningID.value = openingID
  isLoadingLines.value = true
  errorMessage.value = ''
  try {
    lines.value = await listLinesByOpening(openingID)
    selectedLineID.value = lines.value[0]?.id ?? ''
    resetTraining()
    if (selectedLineID.value) {
      await startTrainingSession()
    }
  } catch (error) {
    lines.value = []
    errorMessage.value = toErrorMessage(error)
  } finally {
    isLoadingLines.value = false
  }
}

async function startTrainingSession() {
  if (!selectedLineID.value) {
    errorMessage.value = 'Select a line before starting training.'
    return
  }
  isStartingSession.value = true
  errorMessage.value = ''
  try {
    trainingSession.value = await createTrainingSession({
      lineId: selectedLineID.value,
      mode: 'guided',
    })
    latestAttempt.value = null
    currentPly.value = 0
    moveInput.value = ''
    autoAdvanceLineResponses()
    boardRenderKey.value += 1
    isFocusedTrainingView.value = true
  } catch (error) {
    errorMessage.value = toErrorMessage(error)
  } finally {
    isStartingSession.value = false
  }
}

async function submitMove(overrideMove?: string) {
  const session = trainingSession.value
  const playedMove = (overrideMove ?? moveInput.value).trim()
  if (!session || !playedMove) {
    return
  }

  isSubmittingAttempt.value = true
  errorMessage.value = ''
  let shouldRefreshProgress = false
  try {
    const attempt = await createTrainingAttempt(session.id, {
      plyIndex: currentPly.value,
      playedMoveSan: playedMove,
    })
    latestAttempt.value = attempt
    if (attempt.isCorrect) {
      currentPly.value += 1
      moveInput.value = ''
      autoAdvanceLineResponses()
    } else {
      moveInput.value = playedMove
      boardRenderKey.value += 1
    }
    shouldRefreshProgress = true
  } catch (error) {
    errorMessage.value = toErrorMessage(error)
  } finally {
    isSubmittingAttempt.value = false
  }

  if (shouldRefreshProgress) {
    void refreshProgress()
  }
}

async function onBoardMove(from: string, to: string) {
  if (!canMoveOnBoard.value || isSubmittingAttempt.value) {
    return
  }

  // Never mutate the cached computed board state; validate on a clone.
  const preview = new Chess(practiceChess.value.fen())
  const move = preview.move({ from, to, promotion: 'q' } as any)
  if (!move) {
    return
  }

  moveInput.value = move.san
  await submitMove(move.san)
}

async function refreshProgress() {
  isLoadingProgress.value = true
  try {
    progress.value = await getProgressDashboard()
  } catch (error) {
    errorMessage.value = toErrorMessage(error)
  } finally {
    isLoadingProgress.value = false
  }
}

function resetTraining() {
  trainingSession.value = null
  latestAttempt.value = null
  currentPly.value = 0
  moveInput.value = ''
  isFocusedTrainingView.value = false
  boardRenderKey.value += 1
}

async function selectLine(lineID: string) {
  if (selectedLineID.value === lineID) {
    return
  }
  selectedLineID.value = lineID
  activeMobileView.value = 'board'
  resetTraining()
  await startTrainingSession()
}

async function trainDueLine() {
  const due = progress.value?.dueLines?.[0]
  if (!due) {
    return
  }
  if (due.openingId !== selectedOpeningID.value) {
    await selectOpening(due.openingId)
  }
  await selectLine(due.lineId)
}

function buildPracticePosition(line: Line | null, ply: number): Chess {
  const chess = new Chess()
  if (!line) {
    return chess
  }
  if (line.startFen && line.startFen !== 'startpos') {
    try {
      chess.load(line.startFen)
    } catch {
      // Keep start position if invalid.
    }
  }
  const pliesToApply = Math.min(ply, line.movesSan.length)
  for (let i = 0; i < pliesToApply; i += 1) {
    const move = chess.move(line.movesSan[i], { sloppy: true } as any)
    if (!move) {
      break
    }
  }
  return chess
}

function autoAdvanceLineResponses() {
  if (!trainingSession.value || !selectedLine.value) {
    return
  }

  while (!isTrainingComplete.value && practiceChess.value.turn() !== userTurnColor.value) {
    currentPly.value += 1
  }
}

function toErrorMessage(error: unknown): string {
  if (error instanceof ApiClientError) {
    return error.message
  }
  if (error instanceof Error && error.message.length > 0) {
    return error.message
  }
  return 'Unexpected error while loading openings.'
}

function retryAttempt() {
  if (!trainingSession.value || isTrainingComplete.value) {
    return
  }
  latestAttempt.value = null
  errorMessage.value = ''
  moveInput.value = ''
  boardRenderKey.value += 1
}

function exitTrainingView() {
  isFocusedTrainingView.value = false
}

function resumeTrainingView() {
  if (!hasActiveTrainingSession.value) {
    return
  }
  isFocusedTrainingView.value = true
}

onMounted(() => {
  void loadOpenings()
})
</script>

<template>
  <UApp>
    <div class="min-h-screen bg-default">
      <UContainer :class="isTrainingMode ? 'max-w-none py-1 lg:py-2' : 'py-8 lg:py-12'">
        <UPage>
          <UPageHeader
            v-if="!isTrainingMode"
            headline="Chess-Man"
            title="Opening Trainer Workspace"
            description="Study lines and drill SAN recall with immediate feedback."
          >
            <template #links>
              <UButton size="sm" color="neutral" variant="soft" icon="i-lucide-refresh-cw" @click="void loadOpenings">
                Refresh
              </UButton>
            </template>
          </UPageHeader>

          <UPageBody>
            <UAlert v-if="errorMessage" color="error" variant="soft" icon="i-lucide-triangle-alert" :title="errorMessage" />

            <div v-if="isTrainingMode" class="mx-auto w-full">
              <div class="mb-1 flex items-center justify-between gap-2">
                <div class="min-w-0">
                  <p class="truncate text-xs font-semibold text-highlighted sm:text-sm">
                    {{ selectedOpening?.name || 'Opening' }} - {{ selectedLine?.name || 'Line' }}
                  </p>
                  <p class="text-[11px] text-muted">Focused training mode</p>
                </div>
                <UButton size="sm" color="neutral" variant="soft" icon="i-lucide-panel-right-close" @click="exitTrainingView">
                  Exit Training
                </UButton>
              </div>
              <TrainingLoopCard
                :selected-line="selectedLine"
                :setup-step="setupStep"
                :full-width-mode="isTrainingMode"
                :setup-message="setupMessage"
                :current-ply="currentPly"
                :total-plies="totalPlies"
                :is-starting-session="isStartingSession"
                :training-session="trainingSession"
                :board-render-key="boardRenderKey"
                :board-fen="boardFen"
                :board-orientation="boardOrientation"
                :board-turn-color="boardTurnColor"
                :board-user-color="boardUserColor"
                :can-move-on-board="canMoveOnBoard"
                :legal-moves-by-from="legalMovesByFrom"
                :last-move="boardLastMove"
                :is-training-complete="isTrainingComplete"
                :move-input="moveInput"
                :is-submitting-attempt="isSubmittingAttempt"
                :expected-current-move="expectedCurrentMove"
                :latest-attempt="latestAttempt"
                @start-session="void startTrainingSession()"
                @board-move="(from, to) => void onBoardMove(from, to)"
                @submit-move="void submitMove()"
                @retry-attempt="retryAttempt"
                @update:move-input="moveInput = $event"
              />
            </div>

            <template v-else>
            <div class="mb-4 lg:hidden">
              <UButtonGroup class="w-full">
                <UButton
                  data-testid="mobile-view-board"
                  class="flex-1 justify-center"
                  color="neutral"
                  :variant="activeMobileView === 'board' ? 'solid' : 'soft'"
                  @click="activeMobileView = 'board'"
                >
                  Board
                </UButton>
                <UButton
                  data-testid="mobile-view-setup"
                  class="flex-1 justify-center"
                  color="neutral"
                  :variant="activeMobileView === 'setup' ? 'solid' : 'soft'"
                  @click="activeMobileView = 'setup'"
                >
                  Setup
                </UButton>
                <UButton
                  data-testid="mobile-view-progress"
                  class="flex-1 justify-center"
                  color="neutral"
                  :variant="activeMobileView === 'progress' ? 'solid' : 'soft'"
                  @click="activeMobileView = 'progress'"
                >
                  Progress
                </UButton>
              </UButtonGroup>
            </div>

            <UPageGrid class="gap-6 lg:grid-cols-[minmax(0,1.25fr)_minmax(0,0.75fr)]">
              <div class="space-y-6">
                <div data-testid="board-panel" :class="[activeMobileView === 'board' ? 'block' : 'hidden', 'lg:block']">
                  <TrainingLoopCard
                    :selected-line="selectedLine"
                    :setup-step="setupStep"
                    :full-width-mode="isTrainingMode"
                    :setup-message="setupMessage"
                    :current-ply="currentPly"
                    :total-plies="totalPlies"
                    :is-starting-session="isStartingSession"
                    :training-session="trainingSession"
                    :board-render-key="boardRenderKey"
                    :board-fen="boardFen"
                    :board-orientation="boardOrientation"
                    :board-turn-color="boardTurnColor"
                    :board-user-color="boardUserColor"
                    :can-move-on-board="canMoveOnBoard"
                    :legal-moves-by-from="legalMovesByFrom"
                    :last-move="boardLastMove"
                    :is-training-complete="isTrainingComplete"
                    :move-input="moveInput"
                    :is-submitting-attempt="isSubmittingAttempt"
                    :expected-current-move="expectedCurrentMove"
                    :latest-attempt="latestAttempt"
                    @start-session="void startTrainingSession()"
                    @board-move="(from, to) => void onBoardMove(from, to)"
                    @submit-move="void submitMove()"
                    @retry-attempt="retryAttempt"
                    @update:move-input="moveInput = $event"
                  />
                </div>

                <div data-testid="progress-panel" :class="[activeMobileView === 'progress' ? 'block' : 'hidden', 'lg:block']">
                  <details class="group rounded-lg border border-default bg-default p-3" :open="activeMobileView === 'progress'">
                    <summary
                      data-testid="progress-toggle"
                      class="flex cursor-pointer list-none items-center justify-between text-sm font-medium text-highlighted"
                    >
                      Progress dashboard
                      <UIcon name="i-lucide-chevron-down" class="transition-transform group-open:rotate-180" />
                    </summary>
                    <div class="mt-3">
                      <ProgressDashboardCard
                        :progress="progress"
                        :is-loading-progress="isLoadingProgress"
                        :overall-accuracy="overallAccuracy"
                        @refresh-progress="void refreshProgress()"
                        @train-due-line="void trainDueLine()"
                      />
                    </div>
                  </details>
                </div>
              </div>

              <aside
                data-testid="setup-panel"
                class="space-y-4"
                :class="[activeMobileView === 'setup' ? 'block' : 'hidden', 'lg:sticky lg:top-4 lg:self-start lg:block']"
              >
                <UPageCard title="Training Setup" description="Select your repertoire and line, then start playing moves." icon="i-lucide-sliders-horizontal" variant="outline">
                  <div class="space-y-3 text-sm">
                    <div class="flex items-center justify-between gap-2">
                      <span>1. Choose opening</span>
                      <UBadge :color="selectedOpening ? 'success' : 'neutral'" variant="soft">
                        {{ selectedOpening ? 'Done' : 'Pending' }}
                      </UBadge>
                    </div>
                    <div class="flex items-center justify-between gap-2">
                      <span>2. Choose line</span>
                      <UBadge :color="selectedLine ? 'success' : 'neutral'" variant="soft">
                        {{ selectedLine ? 'Done' : 'Pending' }}
                      </UBadge>
                    </div>
                    <div class="flex items-center justify-between gap-2">
                      <span>3. Start session</span>
                      <UBadge :color="trainingSession ? 'success' : 'neutral'" variant="soft">
                        {{ trainingSession ? 'In Progress' : 'Pending' }}
                      </UBadge>
                    </div>
                    <div v-if="hasActiveTrainingSession" class="pt-1">
                      <UButton
                        block
                        color="primary"
                        variant="soft"
                        icon="i-lucide-expand"
                        @click="resumeTrainingView"
                      >
                        Resume Training
                      </UButton>
                    </div>
                    <p class="text-xs text-muted">{{ setupMessage }}</p>
                  </div>
                </UPageCard>

                <OpeningTreeCard
                  :openings="openings"
                  :lines="lines"
                  :selected-opening-id="selectedOpeningID"
                  :selected-line-id="selectedLineID"
                  :is-loading-openings="isLoadingOpenings"
                  :is-loading-lines="isLoadingLines"
                  @select-opening="void selectOpening($event)"
                  @select-line="void selectLine($event)"
                />
              </aside>
            </UPageGrid>
            </template>
          </UPageBody>
        </UPage>
      </UContainer>
    </div>
  </UApp>
</template>
