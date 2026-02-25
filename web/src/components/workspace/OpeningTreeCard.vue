<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import type { Line, Opening } from '../../services/types'

type FirstMoveGroup = {
  key: string
  label: string
  openings: Opening[]
}

const props = defineProps<{
  openings: Opening[]
  lines: Line[]
  selectedOpeningId: string
  selectedLineId: string
  isLoadingOpenings: boolean
  isLoadingLines: boolean
}>()

const emit = defineEmits<{
  (e: 'select-opening', openingID: string): void
  (e: 'select-line', lineID: string): void
}>()

const searchQuery = ref('')
const expandedGroupKeys = ref<Set<string>>(new Set(['e4', 'd4', 'c4', 'nf3', 'other']))
const expandedOpeningIds = ref<Set<string>>(new Set())

watch(
  () => props.selectedOpeningId,
  (openingID) => {
    if (!openingID) {
      return
    }
    const next = new Set(expandedOpeningIds.value)
    next.add(openingID)
    expandedOpeningIds.value = next
  },
  { immediate: true },
)

const firstMoveGroups = computed<FirstMoveGroup[]>(() => {
  const query = searchQuery.value.trim().toLowerCase()

  const filtered = props.openings.filter((opening) => {
    if (!query) {
      return true
    }

    const selectedOpeningLineMatch = opening.id === props.selectedOpeningId
      && props.lines.some((line) => line.name.toLowerCase().includes(query))

    return opening.name.toLowerCase().includes(query)
      || opening.ecoCode.toLowerCase().includes(query)
      || opening.description.toLowerCase().includes(query)
      || opening.firstMoveSan.toLowerCase().includes(query)
      || selectedOpeningLineMatch
  })

  const buckets = new Map<string, Opening[]>()
  for (const opening of filtered) {
    const key = normalizeFirstMove(opening.firstMoveSan)
    const list = buckets.get(key) ?? []
    list.push(opening)
    buckets.set(key, list)
  }

  const order = ['e4', 'd4', 'c4', 'nf3', 'other']
  return order
    .map((key) => ({
      key,
      label: firstMoveLabel(key),
      openings: (buckets.get(key) ?? []).sort((a, b) => a.name.localeCompare(b.name)),
    }))
    .filter((group) => group.openings.length > 0)
})

function normalizeFirstMove(value: string): string {
  const normalized = value.trim().replace(/^1\./, '').toLowerCase()
  if (normalized === 'e4') {
    return 'e4'
  }
  if (normalized === 'd4') {
    return 'd4'
  }
  if (normalized === 'c4') {
    return 'c4'
  }
  if (normalized === 'nf3') {
    return 'nf3'
  }
  return 'other'
}

function firstMoveLabel(key: string): string {
  if (key === 'e4') {
    return '1.e4'
  }
  if (key === 'd4') {
    return '1.d4'
  }
  if (key === 'c4') {
    return '1.c4'
  }
  if (key === 'nf3') {
    return '1.Nf3'
  }
  return 'Other'
}

function sideLabel(side: Opening['side']): string {
  return side === 'white' ? 'White repertoire' : 'Black repertoire'
}

function isGroupExpanded(key: string): boolean {
  return expandedGroupKeys.value.has(key)
}

function isOpeningExpanded(openingID: string): boolean {
  return expandedOpeningIds.value.has(openingID)
}

function toggleGroup(key: string): void {
  const next = new Set(expandedGroupKeys.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
  }
  expandedGroupKeys.value = next
}

function onOpeningClick(openingID: string): void {
  const next = new Set(expandedOpeningIds.value)
  if (next.has(openingID)) {
    next.delete(openingID)
  } else {
    next.add(openingID)
  }
  expandedOpeningIds.value = next

  if (openingID !== props.selectedOpeningId) {
    emit('select-opening', openingID)
  }
}
</script>

<template>
  <UPageCard title="Opening Tree" description="Organize setup by first move, then opening, then line." icon="i-lucide-git-branch" variant="outline">
    <template #footer>
      <div class="flex justify-end">
        <UBadge color="primary" variant="soft">{{ props.openings.length }} openings</UBadge>
      </div>
    </template>

    <UInput
      v-model="searchQuery"
      class="mb-3"
      icon="i-lucide-search"
      placeholder="Search openings, ECO codes, or lines"
    />

    <p v-if="props.isLoadingOpenings && props.openings.length === 0" class="text-sm text-muted">Loading openings...</p>
    <p v-else-if="props.openings.length === 0" class="text-sm text-muted">No openings available.</p>
    <p v-else-if="firstMoveGroups.length === 0" class="text-sm text-muted">No openings match your search.</p>

    <div v-else class="space-y-2" data-testid="opening-tree">
      <div v-for="group in firstMoveGroups" :key="group.key" class="rounded-lg border border-default">
        <button
          type="button"
          class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left hover:bg-elevated/50"
          @click="toggleGroup(group.key)"
        >
          <div class="flex items-center gap-2">
            <UIcon
              name="i-lucide-chevron-right"
              class="transition-transform"
              :class="{ 'rotate-90': isGroupExpanded(group.key) }"
            />
            <span class="font-medium text-highlighted">{{ group.label }}</span>
          </div>
          <UBadge color="neutral" variant="soft">{{ group.openings.length }}</UBadge>
        </button>

        <div v-if="isGroupExpanded(group.key)" class="space-y-2 border-t border-default p-2">
          <div v-for="opening in group.openings" :key="opening.id" class="rounded-md border border-default">
            <button
              type="button"
              class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left"
              :class="opening.id === props.selectedOpeningId ? 'bg-elevated' : 'hover:bg-elevated/50'"
              @click="onOpeningClick(opening.id)"
            >
              <div class="min-w-0">
                <p class="truncate text-sm font-medium text-highlighted">{{ opening.name }}</p>
                <p class="text-xs text-muted">{{ opening.ecoCode }} - {{ sideLabel(opening.side) }}</p>
              </div>
              <UIcon
                name="i-lucide-chevron-right"
                class="shrink-0 transition-transform"
                :class="{ 'rotate-90': isOpeningExpanded(opening.id) }"
              />
            </button>

            <div
              v-if="isOpeningExpanded(opening.id) && opening.id === props.selectedOpeningId"
              class="space-y-1 border-t border-default p-2"
            >
              <p v-if="props.isLoadingLines" class="text-xs text-muted">Loading lines...</p>
              <p v-else-if="props.lines.length === 0" class="text-xs text-muted">No lines for this opening.</p>
              <div v-else class="space-y-1">
                <button
                  v-for="line in props.lines"
                  :key="line.id"
                  type="button"
                  class="flex w-full items-center justify-between gap-2 rounded px-2 py-2 text-left text-sm"
                  :class="line.id === props.selectedLineId ? 'bg-primary/10 text-highlighted' : 'hover:bg-elevated/60'"
                  @click="emit('select-line', line.id)"
                >
                  <span class="truncate">{{ line.name }}</span>
                  <UBadge color="neutral" variant="soft">{{ line.movesSan.length }} plies</UBadge>
                </button>
              </div>
            </div>

            <div v-else-if="isOpeningExpanded(opening.id)" class="border-t border-default p-2">
              <p class="text-xs text-muted">Select this opening to load lines.</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </UPageCard>
</template>
