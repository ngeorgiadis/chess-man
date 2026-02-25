<script setup lang="ts">
import { computed } from 'vue'

import ChessgroundBoard from './ChessgroundBoard.vue'
import type { Line, TrainingAttempt, TrainingSession } from '../../services/types'
import type { Color } from 'chessground/types'

const props = defineProps<{
  selectedLine: Line | null
  setupStep: 'choose_opening' | 'choose_line' | 'ready_to_start' | 'training'
  setupMessage: string
  currentPly: number
  totalPlies: number
  isStartingSession: boolean
  trainingSession: TrainingSession | null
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
</script>

<template>
  <UPageCard
    title="Training Loop"
    :description="props.selectedLine ? `Selected line: ${props.selectedLine.name}` : 'Pick setup options to begin.'"
    icon="i-lucide-swords"
    variant="outline"
  >
    <template #footer>
      <div class="flex justify-end">
        <UBadge color="success" variant="soft">{{ props.currentPly }} / {{ props.totalPlies }}</UBadge>
      </div>
    </template>

    <div class="flex flex-wrap items-center gap-3">
      <UButton
        color="primary"
        icon="i-lucide-play"
        :loading="props.isStartingSession"
        :disabled="!props.selectedLine"
        @click="emit('start-session')"
      >
        Start Session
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

    <div class="mt-4 w-full max-w-xl">
      <ChessgroundBoard
        :fen="props.boardFen"
        :orientation="props.boardOrientation"
        :turn-color="props.boardTurnColor"
        :user-color="props.boardUserColor"
        :can-interact="props.canMoveOnBoard"
        :legal-moves-by-from="props.legalMovesByFrom"
        :last-move="props.lastMove"
        @move="(from, to) => emit('board-move', from, to)"
      />
      <p class="mt-2 text-xs text-muted">Board orientation: {{ props.boardOrientation }} - Position ply: {{ props.currentPly }}</p>
      <p class="mt-1 text-xs text-muted">Click a piece, then a destination square to submit your move. The line reply plays automatically.</p>
    </div>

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
          @click="emit('retry-attempt')"
        >
          Try Again
        </UButton>
      </template>
    </UAlert>
  </UPageCard>
</template>
