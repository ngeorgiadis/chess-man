<script setup lang="ts">
import { computed, type CSSProperties } from 'vue'

import type { Color } from 'chessground/types'

import type { Line, TrainingAttempt, TrainingSession } from '../../services/types'
import ChessgroundBoard from './ChessgroundBoard.vue'

const props = defineProps<{
  selectedLine: Line | null
  setupStep: 'choose_opening' | 'choose_line' | 'ready_to_start' | 'training'
  fullWidthMode: boolean
  setupMessage: string
  currentPly: number
  totalPlies: number
  isStartingSession: boolean
  trainingSession: TrainingSession | null
  boardRenderKey: number
  boardFen: string
  boardOrientation: Color
  boardTurnColor: Color
  boardUserColor: Color
  canMoveOnBoard: boolean
  legalMovesByFrom: Record<string, string[]>
  lastMove: [string, string] | null
  isTrainingComplete: boolean
  moveInput: string
  isSubmittingAttempt: boolean
  expectedCurrentMove: string
  latestAttempt: TrainingAttempt | null
}>()

const emit = defineEmits<{
  (e: 'start-session'): void
  (e: 'board-move', from: string, to: string): void
  (e: 'submit-move'): void
  (e: 'retry-attempt'): void
  (e: 'update:moveInput', value: string): void
}>()

const moveInputModel = computed({
  get: () => props.moveInput,
  set: (value: string) => emit('update:moveInput', value),
})

const cardTitle = computed(() => (props.fullWidthMode ? '' : 'Training Loop'))
const cardDescription = computed(() =>
  props.fullWidthMode
    ? ''
    : props.selectedLine
      ? `Selected line: ${props.selectedLine.name}`
      : 'Pick setup options to begin.',
)
const cardIcon = computed(() => (props.fullWidthMode ? undefined : 'i-lucide-swords'))

const focusedBoardStyle = computed<CSSProperties>(() => ({
  width: 'min(100%, calc(100vh - 8.5rem))',
  margin: '0 auto',
}))

const defaultBoardStyle = computed<CSSProperties>(() => ({
  maxWidth: '36rem',
}))
</script>

<template>
  <UPageCard :title="cardTitle" :description="cardDescription" :icon="cardIcon" variant="outline">
    <template v-if="!props.fullWidthMode" #footer>
      <div class="flex justify-end">
        <UBadge color="success" variant="soft">{{ props.currentPly }} / {{ props.totalPlies }}</UBadge>
      </div>
    </template>

    <template v-if="props.fullWidthMode">
      <div class="grid gap-4 xl:grid-cols-[minmax(0,1fr)_320px]">
        <div class="w-full">
          <div class="w-full" :style="focusedBoardStyle">
            <ChessgroundBoard
              :fen="props.boardFen"
              :orientation="props.boardOrientation"
              :turn-color="props.boardTurnColor"
              :user-color="props.boardUserColor"
              :can-interact="props.canMoveOnBoard"
              :legal-moves-by-from="props.legalMovesByFrom"
              :last-move="props.lastMove"
              :key="props.boardRenderKey"
              @move="(from, to) => emit('board-move', from, to)"
            />
          </div>
        </div>

        <div class="space-y-3 xl:max-h-[calc(100vh-9.5rem)] xl:overflow-auto xl:pr-1">
          <div class="flex items-center justify-between gap-2">
            <UBadge color="success" variant="soft">{{ props.currentPly }} / {{ props.totalPlies }}</UBadge>
            <UBadge v-if="props.trainingSession" color="neutral" variant="soft">Session {{ props.trainingSession.id }}</UBadge>
          </div>

          <div v-if="!props.trainingSession" class="flex items-center gap-3">
            <UButton
              color="primary"
              icon="i-lucide-play"
              :loading="props.isStartingSession"
              :disabled="!props.selectedLine"
              @click="emit('start-session')"
            >
              Start Session
            </UButton>
          </div>

          <UAlert
            v-if="props.setupStep !== 'training'"
            color="info"
            variant="soft"
            icon="i-lucide-flag"
            :title="props.setupMessage"
          />

          <UAlert
            v-if="props.isTrainingComplete"
            color="success"
            variant="soft"
            icon="i-lucide-circle-check-big"
            title="Line completed. Start a new session to drill again."
          />

          <form v-else class="flex flex-col gap-2" @submit.prevent="emit('submit-move')">
            <UInput
              v-model="moveInputModel"
              placeholder="Enter SAN move (e.g. Nf3, c5, O-O)"
              :disabled="!props.trainingSession || props.isSubmittingAttempt"
            />
            <UButton
              type="submit"
              color="primary"
              :disabled="!props.trainingSession || props.moveInput.trim().length === 0"
              :loading="props.isSubmittingAttempt"
            >
              Submit Move
            </UButton>
          </form>

          <p v-if="props.trainingSession && !props.isTrainingComplete" class="text-sm text-muted">
            Current ply index: {{ props.currentPly }} <span v-if="props.expectedCurrentMove">({{ props.expectedCurrentMove }} expected)</span>
          </p>

          <UAlert
            v-if="props.latestAttempt"
            :color="props.latestAttempt.isCorrect ? 'success' : 'error'"
            variant="soft"
            :icon="props.latestAttempt.isCorrect ? 'i-lucide-check' : 'i-lucide-x'"
            :title="props.latestAttempt.isCorrect ? 'Correct move' : 'Incorrect move'"
            :description="`Expected ${props.latestAttempt.expectedMove}, you played ${props.latestAttempt.playedMove}.`"
          >
            <template #actions>
              <UButton
                v-if="!props.latestAttempt.isCorrect"
                size="xs"
                color="error"
                variant="soft"
                icon="i-lucide-rotate-ccw"
                :disabled="props.isSubmittingAttempt"
                :loading="props.isSubmittingAttempt"
                @click="emit('retry-attempt')"
              >
                Try Again
              </UButton>
            </template>
          </UAlert>
        </div>
      </div>
    </template>

    <template v-else>
      <div class="flex flex-wrap items-center gap-3">
        <UButton
          color="primary"
          icon="i-lucide-play"
          :loading="props.isStartingSession"
          :disabled="!props.selectedLine || Boolean(props.trainingSession)"
          @click="emit('start-session')"
        >
          {{ props.trainingSession ? 'Session Active' : 'Start Session' }}
        </UButton>
        <UBadge v-if="props.trainingSession" color="neutral" variant="soft">Session {{ props.trainingSession.id }}</UBadge>
      </div>

      <UAlert
        v-if="props.setupStep !== 'training'"
        class="mt-4"
        color="info"
        variant="soft"
        icon="i-lucide-flag"
        :title="props.setupMessage"
      />

      <div class="mt-4 w-full" :style="defaultBoardStyle">
        <ChessgroundBoard
          :fen="props.boardFen"
          :orientation="props.boardOrientation"
          :turn-color="props.boardTurnColor"
          :user-color="props.boardUserColor"
          :can-interact="props.canMoveOnBoard"
          :legal-moves-by-from="props.legalMovesByFrom"
          :last-move="props.lastMove"
          :key="props.boardRenderKey"
          @move="(from, to) => emit('board-move', from, to)"
        />
      </div>
      <p class="mt-2 text-xs text-muted">Board orientation: {{ props.boardOrientation }} - Position ply: {{ props.currentPly }}</p>
      <p class="mt-1 text-xs text-muted">Click a piece, then a destination square to submit your move. The line reply plays automatically.</p>

      <UAlert
        v-if="props.isTrainingComplete"
        class="mt-4"
        color="success"
        variant="soft"
        icon="i-lucide-circle-check-big"
        title="Line completed. Start a new session to drill again."
      />

      <form v-else class="mt-4 flex flex-wrap items-center gap-3" @submit.prevent="emit('submit-move')">
        <UInput
          v-model="moveInputModel"
          class="min-w-72 flex-1"
          placeholder="Enter SAN move (e.g. Nf3, c5, O-O)"
          :disabled="!props.trainingSession || props.isSubmittingAttempt"
        />
        <UButton
          type="submit"
          color="primary"
          :disabled="!props.trainingSession || props.moveInput.trim().length === 0"
          :loading="props.isSubmittingAttempt"
        >
          Submit Move
        </UButton>
      </form>

      <p v-if="props.trainingSession && !props.isTrainingComplete" class="mt-3 text-sm text-muted">
        Current ply index: {{ props.currentPly }} <span v-if="props.expectedCurrentMove">({{ props.expectedCurrentMove }} expected)</span>
      </p>

      <UAlert
        v-if="props.latestAttempt"
        class="mt-4"
        :color="props.latestAttempt.isCorrect ? 'success' : 'error'"
        variant="soft"
        :icon="props.latestAttempt.isCorrect ? 'i-lucide-check' : 'i-lucide-x'"
        :title="props.latestAttempt.isCorrect ? 'Correct move' : 'Incorrect move'"
        :description="`Expected ${props.latestAttempt.expectedMove}, you played ${props.latestAttempt.playedMove}.`"
      >
        <template #actions>
          <UButton
            v-if="!props.latestAttempt.isCorrect"
            size="xs"
            color="error"
            variant="soft"
            icon="i-lucide-rotate-ccw"
            :disabled="props.isSubmittingAttempt"
            :loading="props.isSubmittingAttempt"
            @click="emit('retry-attempt')"
          >
            Try Again
          </UButton>
        </template>
      </UAlert>
    </template>
  </UPageCard>
</template>
