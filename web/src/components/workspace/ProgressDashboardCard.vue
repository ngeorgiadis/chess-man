<script setup lang="ts">
import type { ProgressDashboard } from '../../services/types'

const props = defineProps<{
  progress: ProgressDashboard | null
  isLoadingProgress: boolean
  overallAccuracy: string
}>()

const emit = defineEmits<{
  (e: 'refresh-progress'): void
  (e: 'train-due-line'): void
}>()

function formatAccuracy(value: number): string {
  return `${Math.round(value * 100)}%`
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return value
  }
  return date.toLocaleString()
}
</script>

<template>
  <UPageCard title="Progress Dashboard" description="Track retention, due reviews, and recent move quality." icon="i-lucide-chart-line" variant="outline">
    <template #footer>
      <div class="flex justify-end">
        <UButton size="sm" color="neutral" variant="soft" icon="i-lucide-refresh-cw" :loading="props.isLoadingProgress" @click="emit('refresh-progress')">
          Refresh Metrics
        </UButton>
      </div>
    </template>

    <p v-if="props.isLoadingProgress && !props.progress" class="text-sm text-muted">Loading progress metrics...</p>
    <template v-else-if="props.progress">
      <UPageGrid class="gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div class="rounded-lg border border-default p-3">
          <p class="text-xs text-muted">Tracked Lines</p>
          <p class="text-xl font-semibold text-highlighted">{{ props.progress.summary.totalLines }}</p>
        </div>
        <div class="rounded-lg border border-default p-3">
          <p class="text-xs text-muted">Due Reviews</p>
          <p class="text-xl font-semibold text-highlighted">{{ props.progress.summary.dueLines }}</p>
        </div>
        <div class="rounded-lg border border-default p-3">
          <p class="text-xs text-muted">Attempts</p>
          <p class="text-xl font-semibold text-highlighted">{{ props.progress.summary.attempts }}</p>
        </div>
        <div class="rounded-lg border border-default p-3">
          <p class="text-xs text-muted">Overall Accuracy</p>
          <p class="text-xl font-semibold text-highlighted">{{ props.overallAccuracy }}</p>
        </div>
      </UPageGrid>

      <div class="mt-5 grid gap-5 lg:grid-cols-2">
        <div class="rounded-lg border border-default p-3">
          <div class="mb-3 flex items-center justify-between gap-2">
            <p class="font-medium text-highlighted">Due Lines</p>
            <UButton size="xs" color="primary" variant="soft" icon="i-lucide-play" :disabled="props.progress.dueLines.length === 0" @click="emit('train-due-line')">
              Train Due Line
            </UButton>
          </div>
          <p v-if="props.progress.dueLines.length === 0" class="text-sm text-muted">No lines due right now.</p>
          <div v-else class="space-y-2">
            <div v-for="line in props.progress.dueLines" :key="`due-${line.lineId}`" class="rounded-md border border-default p-2">
              <div class="flex items-center justify-between gap-2">
                <p class="text-sm font-medium text-highlighted">{{ line.lineName }}</p>
                <UBadge color="warning" variant="soft">Due</UBadge>
              </div>
              <p class="text-xs text-muted">{{ line.openingName }} - {{ formatAccuracy(line.accuracy) }}</p>
            </div>
          </div>
        </div>

        <div class="rounded-lg border border-default p-3">
          <p class="mb-3 font-medium text-highlighted">Weakest Lines</p>
          <p v-if="props.progress.weakestLines.length === 0" class="text-sm text-muted">No weakness data yet.</p>
          <div v-else class="space-y-2">
            <div
              v-for="line in props.progress.weakestLines"
              :key="`weak-${line.lineId}`"
              class="rounded-md border border-default p-2"
            >
              <div class="flex items-center justify-between gap-2">
                <p class="text-sm font-medium text-highlighted">{{ line.lineName }}</p>
                <UBadge color="error" variant="soft">{{ formatAccuracy(line.accuracy) }}</UBadge>
              </div>
              <p class="text-xs text-muted">{{ line.attempts }} attempts - {{ line.openingName }}</p>
            </div>
          </div>
        </div>
      </div>

      <div class="mt-5 rounded-lg border border-default p-3">
        <p class="mb-3 font-medium text-highlighted">Recent Attempts</p>
        <p v-if="props.progress.recentAttempts.length === 0" class="text-sm text-muted">No attempts yet.</p>
        <div v-else class="space-y-2">
          <div
            v-for="attempt in props.progress.recentAttempts"
            :key="attempt.attemptId"
            class="flex flex-wrap items-center justify-between gap-2 rounded-md border border-default p-2"
          >
            <div>
              <p class="text-sm font-medium text-highlighted">{{ attempt.lineName || 'Unknown line' }}</p>
              <p class="text-xs text-muted">
                Played {{ attempt.playedMove }}, expected {{ attempt.expectedMove }} -
                {{ formatDateTime(attempt.createdAt) }}
              </p>
            </div>
            <UBadge :color="attempt.isCorrect ? 'success' : 'error'" variant="soft">
              {{ attempt.isCorrect ? 'Correct' : 'Wrong' }}
            </UBadge>
          </div>
        </div>
      </div>
    </template>
  </UPageCard>
</template>
