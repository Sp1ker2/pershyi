import { readFileSync } from 'node:fs'
import { expect, test, type Browser, type BrowserContext, type Page } from '@playwright/test'

/** The tests know the answers from the same files as the game. */
const answers = new Map<string, string>()
for (const line of readFileSync('../server/internal/pack/own.txt', 'utf8').split('\n')) {
  const at = line.lastIndexOf(' = ')
  if (at > 0) answers.set(line.slice(0, at).trim(), line.slice(at + 3).split(' / ')[0]!)
}
export const right = (question: string) => answers.get(question.trim())

/** One address may have 24 connections, so the phones leave after every test. */
export const used: BrowserContext[] = []
test.afterEach(() => Promise.all(used.splice(0).map((c) => c.close())))

export async function open(browser: Browser, screen: Page, names: string[]) {
  await screen.goto('/')
  await screen.getByRole('button', { name: 'Нова гра на цьому екрані' }).click()
  await expect(screen.getByRole('img', { name: /QR-код/ })).toBeVisible()
  const code = /(\d{4})$/.exec(screen.url())![1]!
  const phones: Page[] = []
  for (const [i, name] of names.entries()) {
    const context = await browser.newContext({ viewport: { width: 390, height: 780 }, hasTouch: true, isMobile: true })
    used.push(context)
    const phone = await context.newPage()
    await phone.goto(`/#/${code}`)
    await phone.getByLabel('Як вас звати?').fill(name)
    await phone.getByRole('button', { name: `Герой ${((i * 3) % 12) + 1}`, exact: true }).click()
    await phone.getByRole('button', { name: 'Граю!' }).click()
    await expect(phone.getByText('Ви в грі!')).toBeVisible()
    phones.push(phone)
  }
  await expect(screen.locator('.crowd li')).toHaveCount(names.length)
  return { code, phones }
}
export const phase = (page: Page) => page.locator('section').first()
