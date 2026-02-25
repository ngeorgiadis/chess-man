import { expect, test } from '@playwright/test'

async function getProgressAttempts(request: { get: (url: string) => Promise<{ json: () => Promise<any> }> }) {
  const response = await request.get('/api/v1/progress')
  const body = await response.json()
  return body.result?.summary?.attempts ?? 0
}

test('board is visible immediately and setup tree is present', async ({ page }) => {
  await page.goto('/')

  await expect(page.getByTestId('practice-board')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Exit Training' })).toBeVisible()
  await expect(page.getByText(/Selected line:/)).toBeVisible()
})

test('user can complete setup, start session, and submit a move', async ({ page }) => {
  await page.goto('/')

  await expect(page.locator('span', { hasText: /^Session / })).toBeVisible()

  const hint = page.locator('p', { hasText: 'Current ply index:' })
  await expect(hint).toBeVisible()
  const hintText = (await hint.textContent()) ?? ''
  const expectedMove = hintText.match(/\(([^)]+) expected\)/)?.[1] ?? 'e4'

  const sanInput = page.getByPlaceholder('Enter SAN move (e.g. Nf3, c5, O-O)')
  await sanInput.fill(expectedMove)
  await page.getByRole('button', { name: 'Submit Move' }).click()

  await expect(page.getByText(/Correct move|Incorrect move/)).toBeVisible()
})

test('mobile switch defaults to board and can navigate setup/progress', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 })
  await page.goto('/')

  await page.getByRole('button', { name: 'Exit Training' }).click()
  await expect(page.getByTestId('board-panel')).toBeVisible()
  await expect(page.getByTestId('setup-panel')).toBeHidden()

  await page.getByTestId('mobile-view-setup').click()
  await expect(page.getByTestId('setup-panel')).toBeVisible()
  await expect(page.getByTestId('board-panel')).toBeHidden()

  await page.getByTestId('mobile-view-progress').click()
  await expect(page.getByTestId('progress-panel')).toBeVisible()
  await expect(page.getByTestId('progress-toggle')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Refresh Metrics' })).toBeVisible()
})

test('progress attempts increase after recording a training attempt', async ({ page, request }) => {
  const attemptsBefore = await getProgressAttempts(request)

  const createSessionResponse = await request.post('/api/v1/training/sessions', {
    data: { lineId: 'sicilian-open-main', mode: 'guided' },
  })
  const createSessionBody = await createSessionResponse.json()
  const sessionID = createSessionBody.result.id as string

  await request.post(`/api/v1/training/sessions/${sessionID}/attempts`, {
    data: { plyIndex: 0, playedMoveSan: 'e4' },
  })

  const attemptsAfter = await getProgressAttempts(request)
  expect(attemptsAfter).toBeGreaterThanOrEqual(attemptsBefore + 1)

  await page.goto('/')
  await page.getByRole('button', { name: 'Exit Training' }).click()
  await page.getByTestId('progress-toggle').click()
  await page.getByRole('button', { name: 'Refresh Metrics' }).click()
  await expect(page.getByText('Recent Attempts')).toBeVisible()
})
