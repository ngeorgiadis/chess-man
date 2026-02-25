import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import * as openingsService from './services/openingsService'
import * as progressService from './services/progressService'
import * as trainingService from './services/trainingService'

vi.mock('./services/openingsService', () => ({
  listOpenings: vi.fn(),
  listLinesByOpening: vi.fn(),
}))

vi.mock('./services/progressService', () => ({
  getProgressDashboard: vi.fn(),
}))

vi.mock('./services/trainingService', () => ({
  createTrainingSession: vi.fn(),
  createTrainingAttempt: vi.fn(),
}))

const UApp = defineComponent({ template: '<div><slot /></div>' })
const UContainer = defineComponent({ template: '<div><slot /></div>' })
const UPage = defineComponent({ template: '<div><slot /></div>' })
const UPageBody = defineComponent({ template: '<div><slot /></div>' })
const UPageGrid = defineComponent({ template: '<div><slot /></div>' })
const UBadge = defineComponent({ template: '<span><slot /></span>' })
const UAlert = defineComponent({
  props: { title: String, description: String },
  template: '<div><p v-if="title">{{ title }}</p><p v-if="description">{{ description }}</p><slot /></div>',
})
const UPageHeader = defineComponent({
  props: { headline: String, title: String, description: String },
  template:
    '<header><p>{{ headline }}</p><h1>{{ title }}</h1><p>{{ description }}</p><slot name="links" /></header>',
})
const UPageCard = defineComponent({
  props: { title: String, description: String },
  template:
    '<section><h2 v-if="title">{{ title }}</h2><p v-if="description">{{ description }}</p><slot /><slot name="footer" /></section>',
})
const UButton = defineComponent({
  emits: ['click'],
  props: {
    disabled: { type: Boolean, default: false },
    type: { type: String, default: 'button' },
  },
  template: '<button :type="type" :disabled="disabled" @click="$emit(\'click\', $event)"><slot /></button>',
})
const UInput = defineComponent({
  emits: ['update:modelValue'],
  props: {
    modelValue: { type: String, default: '' },
    disabled: { type: Boolean, default: false },
    placeholder: { type: String, default: '' },
  },
  template:
    '<input :disabled="disabled" :value="modelValue" :placeholder="placeholder" @input="$emit(\'update:modelValue\', $event.target.value)" />',
})
const UButtonGroup = defineComponent({ template: '<div><slot /></div>' })
const UIcon = defineComponent({ template: '<i />' })

async function mountApp() {
  const { default: App } = await import('./App.vue')
  return mount(App, {
    global: {
      components: {
        UApp,
        UContainer,
        UPage,
        UPageBody,
        UPageGrid,
        UPageHeader,
        UPageCard,
        UButton,
        UBadge,
        UAlert,
        UInput,
        UButtonGroup,
        UIcon,
      },
    },
  })
}

describe('App', () => {
  beforeEach(() => {
    vi.mocked(openingsService.listOpenings).mockResolvedValue([
      { id: 'sicilian-defense', name: 'Sicilian Defense', ecoCode: 'B20', side: 'black', firstMoveSan: 'e4', description: 'desc' },
      { id: 'queens-gambit', name: "Queen's Gambit", ecoCode: 'D06', side: 'white', firstMoveSan: 'd4', description: 'desc' },
    ])
    vi.mocked(openingsService.listLinesByOpening).mockImplementation(async (openingID: string) => {
      if (openingID === 'queens-gambit') {
        return [
          {
            id: 'qg-declined-main',
            openingId: 'queens-gambit',
            name: "Queen's Gambit Declined Mainline",
            movesSan: ['d4', 'd5', 'c4'],
            startFen: 'startpos',
          },
        ]
      }

      return [
        {
          id: 'sicilian-open-main',
          openingId: 'sicilian-defense',
          name: 'Open Sicilian Main Setup',
          movesSan: ['e4', 'c5'],
          startFen: 'startpos',
        },
      ]
    })
    vi.mocked(progressService.getProgressDashboard).mockResolvedValue({
      summary: { totalLines: 1, dueLines: 0, attempts: 0, correct: 0, accuracy: 0 },
      lines: [],
      dueLines: [],
      weakestLines: [],
      recentAttempts: [],
    })
    vi.mocked(trainingService.createTrainingSession).mockResolvedValue({
      id: 'sess_1',
      userId: 'demo-user',
      lineId: 'sicilian-open-main',
      mode: 'guided',
      startedAt: new Date().toISOString(),
    })
    vi.mocked(trainingService.createTrainingAttempt).mockResolvedValue({
      id: 'att_1',
      sessionId: 'sess_1',
      plyIndex: 0,
      expectedMove: 'e4',
      playedMove: 'e4',
      isCorrect: true,
      createdAt: new Date().toISOString(),
    })
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('loads openings and lines on mount', async () => {
    const wrapper = await mountApp()
    await flushPromises()

    expect(openingsService.listOpenings).toHaveBeenCalledTimes(1)
    expect(openingsService.listLinesByOpening).toHaveBeenCalledWith('sicilian-defense')
    expect(wrapper.text()).toContain('Sicilian Defense')
    expect(wrapper.text()).toContain('Open Sicilian Main Setup')
  })

  it('switches opening and updates line detail panel', async () => {
    const wrapper = await mountApp()
    await flushPromises()
    await flushPromises()

    const queensGambitButton = wrapper
      .findAllComponents(UButton)
      .find((b) => b.text().includes("Queen's Gambit"))
    expect(queensGambitButton).toBeTruthy()
    await queensGambitButton!.vm.$emit('click')
    await flushPromises()

    expect(openingsService.listLinesByOpening).toHaveBeenCalledWith('queens-gambit')
    expect(wrapper.text()).toContain("Queen's Gambit Declined Mainline")
    expect(wrapper.text()).toContain('Progress Dashboard')
  })
})
