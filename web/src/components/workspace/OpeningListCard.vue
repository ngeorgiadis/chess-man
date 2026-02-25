<script setup lang="ts">
import type { Opening } from '../../services/types'

const props = defineProps<{
  openings: Opening[]
  selectedOpeningId: string
  isLoadingOpenings: boolean
}>()

const emit = defineEmits<{
  (e: 'select-opening', openingID: string): void
}>()

function sideLabel(side: Opening['side']): string {
  return side === 'white' ? 'White repertoire' : 'Black repertoire'
}
</script>

<template>
  <UPageCard title="Opening List" description="Choose a repertoire family to load lines." icon="i-lucide-list" variant="outline">
    <template #footer>
      <div class="flex justify-end">
        <UBadge color="primary" variant="soft">{{ props.openings.length }}</UBadge>
      </div>
    </template>

    <p v-if="props.isLoadingOpenings" class="text-sm text-muted">Loading openings...</p>
    <p v-else-if="props.openings.length === 0" class="text-sm text-muted">No openings available.</p>

    <div v-else class="space-y-2">
      <UButton
        v-for="opening in props.openings"
        :key="opening.id"
        color="neutral"
        :variant="opening.id === props.selectedOpeningId ? 'soft' : 'ghost'"
        block
        class="justify-start rounded-lg border border-default p-3 text-left"
        @click="emit('select-opening', opening.id)"
      >
        <div class="w-full">
          <div class="flex items-center justify-between gap-2">
            <span class="font-medium text-highlighted">{{ opening.name }}</span>
            <span class="text-xs text-muted">{{ opening.ecoCode }}</span>
          </div>
          <p class="mt-1 text-sm text-muted">{{ opening.description }}</p>
          <p class="mt-1 text-xs text-toned">{{ sideLabel(opening.side) }}</p>
        </div>
      </UButton>
    </div>
  </UPageCard>
</template>
