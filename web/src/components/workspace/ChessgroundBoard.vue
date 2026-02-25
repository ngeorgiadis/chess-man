<script setup lang="ts">
import { Chessground } from 'chessground'
import type { Api } from 'chessground/api'
import type { Config } from 'chessground/config'
import type { Color, Dests, Key } from 'chessground/types'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import 'chessground/assets/chessground.base.css'
import 'chessground/assets/chessground.brown.css'
import 'chessground/assets/chessground.cburnett.css'

const props = defineProps<{
  fen: string
  orientation: Color
  turnColor: Color
  userColor: Color
  canInteract: boolean
  legalMovesByFrom: Record<string, string[]>
  lastMove: [string, string] | null
}>()

const emit = defineEmits<{
  (e: 'move', from: string, to: string): void
}>()

const boardEl = ref<HTMLElement | null>(null)
let api: Api | null = null

const boardConfig = computed<Config>(() => ({
  fen: props.fen,
  orientation: props.orientation,
  turnColor: props.turnColor,
  lastMove: props.lastMove ? [props.lastMove[0] as Key, props.lastMove[1] as Key] : undefined,
  viewOnly: !props.canInteract,
  disableContextMenu: true,
  animation: {
    enabled: true,
    duration: 220,
  },
  movable: {
    free: false,
    color: props.canInteract ? props.userColor : undefined,
    dests: toDests(props.legalMovesByFrom),
    showDests: true,
    events: {
      after: (from, to) => {
        emit('move', from, to)
      },
    },
  },
  draggable: {
    enabled: props.canInteract,
  },
  selectable: {
    enabled: props.canInteract,
  },
  highlight: {
    lastMove: true,
    check: true,
  },
}))

onMounted(() => {
  if (!boardEl.value) {
    return
  }
  api = Chessground(boardEl.value, boardConfig.value)
})

watch(boardConfig, (value) => {
  if (!api) {
    return
  }
  api.set(value)
}, { deep: true })

onBeforeUnmount(() => {
  if (!api) {
    return
  }
  api.destroy()
  api = null
})

function toDests(value: Record<string, string[]>): Dests {
  const map: Dests = new Map()
  for (const from of Object.keys(value)) {
    const destinations = value[from]
      .filter((square) => square.length === 2)
      .map((square) => square as Key)
    if (destinations.length > 0 && from.length === 2) {
      map.set(from as Key, destinations)
    }
  }
  return map
}
</script>

<template>
  <div ref="boardEl" class="cg-wrap board-surface" data-testid="practice-board" />
</template>

<style scoped>
.board-surface {
  width: 100%;
  aspect-ratio: 1 / 1;
  border-radius: 0.5rem;
  overflow: hidden;
  border: 1px solid var(--ui-border);
}
</style>
