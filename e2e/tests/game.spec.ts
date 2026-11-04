import { expect, test, type Page } from '@playwright/test'

// End-to-end against the real binary: the presenter enables and starts the quiz,
// a player joins by the shared link, answers and sees the reveal, and the
// presenter stops the game so the report is written (specs/13 M7).
const token = process.env.QQ_TOKEN ?? ''

type QuizItem = { id: number; name: string | null; state: string }

async function firstQuiz(page: Page): Promise<QuizItem> {
  const res = await page.request.get('/api/admin/quizzes', {
    headers: { 'X-QQ-Token': token },
  })
  expect(res.ok()).toBeTruthy()
  const body = (await res.json()) as { items: QuizItem[] }
  expect(body.items.length).toBeGreaterThan(0)
  return body.items[0]
}

// resetQuiz puts the quiz back to `loaded` so the spec can run twice in a row
// (desktop and mobile projects share the same server).
async function resetQuiz(page: Page): Promise<QuizItem> {
  const quiz = await firstQuiz(page)
  const auth = { 'X-QQ-Token': token }
  await page.request.post(`/api/admin/quizzes/${quiz.id}/stop`, { headers: auth })
  await page.request.post(`/api/admin/quizzes/${quiz.id}/disable`, { headers: auth })
  return firstQuiz(page)
}

test('apresentador habilita, jogador entra, responde e o resultado é gravado', async ({
  browser,
  page,
}) => {
  const quiz = await resetQuiz(page)

  // The panel opens with the token in the URL and drops it from the address bar.
  await page.goto(`/admin?token=${token}`)
  await expect(page.getByText('Quizzes encontrados na pasta do executável.')).toBeVisible()
  expect(page.url()).not.toContain('token=')
  await page.getByRole('link', { name: 'Administrar' }).first().click()
  await expect(page.getByText(`código ${quiz.id}`)).toBeVisible()

  await page.getByRole('button', { name: 'Habilitar' }).click()
  await expect(page.getByText('recebendo jogadores')).toBeVisible()
  await expect(page.getByText(String(quiz.id)).first()).toBeVisible()

  // A player joins from the shared link, in its own context (own cookie jar).
  const playerContext = await browser.newContext()
  const player = await playerContext.newPage()
  await player.goto(`/q/${quiz.id}`)
  await player.getByPlaceholder('Seu nome').fill('Teste E2E')
  await player.getByRole('button', { name: 'Entrar' }).click()
  await expect(player.getByText('Sala de espera')).toBeVisible()
  await expect(player.getByText('Teste E2E').first()).toBeVisible()

  // The presenter sees the player arrive and starts the game.
  await expect(page.getByText('Teste E2E').first()).toBeVisible()
  await page.getByRole('button', { name: 'Iniciar partida' }).click()
  await expect(page.getByText('em andamento')).toBeVisible()

  // Question on the player (no answer key in the payload before the reveal).
  await expect(player.getByText(/Pergunta 1 de/)).toBeVisible()
  const choices = player.locator('button[aria-pressed]')
  await expect(choices.first()).toBeVisible()
  await choices.first().click()
  await expect(player.getByText(/sua resposta/)).toBeVisible()

  // Closing the question shows the reveal and the partial scoreboard.
  await page.getByRole('button', { name: 'Encerrar e gravar resultado' }).click()
  await expect(page.getByText(/results\//)).toBeVisible()

  await playerContext.close()
})
