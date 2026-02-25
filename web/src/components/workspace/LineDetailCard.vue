<script setup lang="ts">
import type { Line, Opening } from '../../services/types'

const props = defineProps<{
  selectedOpening: Opening | null
  lines: Line[]
  selectedLineId: string
  isLoadingLines: boolean
}>()

const emit = defineEmits<{
  (e: 'select-line', lineID: string): void
}>()
</script>

<template>
  <UPageCard title="Line Detail" description="Inspect move sequence and pick a line for training." icon="i-lucide-route" variant="outline">
    <template #footer>
      <div class="flex justify-end">
        <UBadge color="neutral" variant="soft">{{ props.lines.length }}</UBadge>
      </div>
    </template>

    <p v-if="!props.selectedOpening" class="text-sm text-muted">Select an opening to see lines.</p>
    <template v-else>
      <p class="mb-4 text-sm text-toned">
        <span class="font-medium text-highlighted">{{ props.selectedOpening.name }}</span>
      </p>
      <p v-if="props.isLoadingLines" class="text-sm text-muted">Loading lines...</p>
      <p v-else-if="props.lines.length === 0" class="text-sm text-muted">No lines found for this opening.</p>

      <div v-else class="space-y-3">
        <div
          v-for="line in props.lines"
          :key="line.id"
          class="cursor-pointer rounded-lg border border-default p-3 transition hover:border-accented"
          :class="{ 'bg-elevated': line.id === props.selectedLineId }"
          @click="emit('select-line', line.id)"
        >
          <p class="mb-2 font-medium text-highlighted">{{ line.name }}</p>
          <div class="flex flex-wrap gap-2">
            <UBadge v-for="(move, index) in line.movesSan" :key="`${line.id}-${index}`" color="neutral" variant="soft">
              {{ index + 1 }}. {{ move }}
            </UBadge>
          </div>
        </div>
      </div>
    </template>
  </UPageCard>
</template>
