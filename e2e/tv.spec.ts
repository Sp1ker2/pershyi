import { expect, test, type Browser, type Page } from '@playwright/test'
import { open, used } from './table'

/** A television: a page of 960 by 540 and nothing but arrows and OK. */
async function television(browser: Browser, path = '/tv') {
  const context = await browser.newContext({ viewport: { width: 960, height: 540 }, deviceScaleFactor: 2 })
  used.push(context)
  const tv = await context.newPage()
  await tv.goto(path)
  return tv
}
async function letIn(browser: Browser, laptop: Page) {
  const tv = await television(browser)
  const number = (await tv.locator('.number').textContent())!
  await laptop.getByRole('button', { name: number, exact: true }).click()
  await expect(laptop.getByText('Телевізор під’єднано')).toBeVisible()
  return tv
}
const focused = (page: Page) => page.evaluate(() => document.activeElement?.getAttribute('aria-label') ?? document.activeElement?.textContent ?? '')

test('the laptop lets the television in, and both run one game', async ({ browser, page }) => {
  await open(browser, page, ['Мама', 'Тато'])
  const tv = await letIn(browser, page)
  await expect(tv.locator('.crowd li')).toHaveCount(2)
  await expect(tv.getByRole('img', { name: /QR-код/ })).toBeVisible()

  // What is set on one screen is seen on the other.
  await page.getByRole('button', { name: '1', exact: true }).click()
  await expect(tv.getByRole('button', { name: '1', exact: true })).toHaveAttribute('aria-pressed', 'true')

  // From here on only the remote control.
  await expect.poll(() => focused(tv)).toBe('Почати гру')
  await tv.keyboard.press('Enter')
  await expect(page.locator('.line')).toHaveCount(6)
  await expect.poll(() => focused(tv)).toMatch(/, 100$/)
  const first = await focused(tv)
  await tv.keyboard.press('ArrowRight')
  expect(await focused(tv)).toBe(first.replace(/100$/, '200'))
  await tv.keyboard.press('ArrowDown')
  expect(await focused(tv)).toMatch(/, 200$/)
  expect(await focused(tv)).not.toBe(first.replace(/100$/, '200'))
  for (let i = 0; i < 6; i++) await tv.keyboard.press('ArrowDown')
  expect(await focused(tv)).toBe('Шлакоблокунь, 200')
  await tv.keyboard.press('Enter')
  await expect(page.locator('.options li')).toHaveCount(4)

  // A hasty OK stops the clock and loses nothing; the same button goes on.
  await expect.poll(() => focused(tv)).toBe('Пауза')
  await tv.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Грати' })).toBeVisible()
  await tv.keyboard.press('Enter')
  await tv.keyboard.press('ArrowRight')
  await tv.keyboard.press('Enter')
  await expect(page.locator('.options .yes')).toHaveCount(1)
  await expect.poll(() => focused(tv)).toBe('Далі')
  await page.getByRole('button', { name: 'Далі' }).click()
  await expect(tv.locator('.line')).toHaveCount(6)
})

test('a television that was switched off comes back to the game', async ({ browser, page }) => {
  await open(browser, page, ['Мама'])
  const tv = await letIn(browser, page)
  await expect(tv.locator('.crowd li')).toHaveCount(1)
  await page.getByRole('button', { name: 'Почати гру' }).click()
  await tv.goto('about:blank')
  await tv.goto('/tv')
  await expect(tv.locator('.line')).toHaveCount(6)
})

test('a new room takes the television and the phones along', async ({ browser, page }) => {
  const { code, phones } = await open(browser, page, ['Мама', 'Тато'])
  const tv = await letIn(browser, page)
  await expect(tv.locator('.crowd li')).toHaveCount(2)
  await page.getByRole('link', { name: 'Хто перший' }).click()
  await expect(page.getByRole('link', { name: 'Повернутися до гри' })).toBeVisible()
  await page.getByRole('button', { name: 'Нова гра на цьому екрані' }).click()
  await expect(page.locator('.crowd li')).toHaveCount(2)
  const now = page.url().slice(-4)
  expect(now).not.toBe(code)
  await expect(tv.locator('.digits')).toHaveText(now)
  for (const phone of phones) await expect(phone.getByText('Ви в грі!')).toBeVisible()
})

test('nobody else can let a television in or see the game', async ({ browser, page }) => {
  const { code, phones } = await open(browser, page, ['Мама'])
  const tv = await television(browser)
  await expect(tv.locator('.number')).toHaveText(/^\d{3}$/)
  const number = Number(await tv.locator('.number').textContent())
  const status = await phones[0]!.evaluate(async ([code, number]) => (await fetch(`/api/rooms/${code}/screens`, { method: 'POST', body: JSON.stringify({ number }), headers: { 'X-Key': 'guess' } })).status, [code, number] as const)
  expect(status).toBe(403)
  await phones[0]!.goto(`/#/screen/${code}`)
  await expect(phones[0]!.getByText('Цю гру веде інший екран')).toBeVisible()
  await expect(tv.locator('.number')).toBeVisible()
})

test('everything fits the television, and it does not fall asleep', async ({ browser, page }) => {
  await open(browser, page, ['Олександра-Мар', 'Тато', 'Оля', 'Богдан', 'Бабуся', 'Дідусь', 'Марічка', 'Іванко'])
  const context = await browser.newContext({ viewport: { width: 960, height: 540 } })
  used.push(context)
  // At home the address is plain http, and there browsers have no lock for the screen.
  await context.addInitScript(() => Object.defineProperty(Navigator.prototype, 'wakeLock', { value: undefined }))
  const tv = await context.newPage()
  await tv.goto('/tv')
  await page.getByRole('button', { name: (await tv.locator('.number').textContent())!, exact: true }).click()
  await expect(tv.locator('.crowd li')).toHaveCount(8)
  const fits = async (what: string) =>
    expect(await tv.evaluate(() => [document.documentElement.scrollWidth - innerWidth, document.documentElement.scrollHeight - innerHeight]), what).toEqual([0, 0])
  if (process.env.SHOTS) await tv.screenshot({ path: process.env.SHOTS + '/lobby8.png' })
  await fits('lobby')
  await expect.poll(() => tv.evaluate(() => document.querySelector<HTMLVideoElement>('video.film')!.currentTime)).toBeGreaterThan(0)
  await tv.keyboard.press('Enter')
  await expect(tv.locator('.line')).toHaveCount(6)
  await fits('board')
  await page.locator('.line', { hasText: 'Шлакоблокунь' }).getByRole('button').last().click()
  await expect(tv.locator('.options li')).toHaveCount(4)
  if (process.env.SHOTS) await tv.waitForTimeout(600), await tv.screenshot({ path: process.env.SHOTS + '/question8.png' })
  await fits('question')
  await page.getByRole('button', { name: 'Пропустити' }).click()
  await expect(tv.locator('.options .yes')).toHaveCount(1)
  await fits('answer')
})

test('nothing makes a sound until somebody asks for it', async ({ browser, page }) => {
  await page.addInitScript(() => {
    const start = OscillatorNode.prototype.start
    Object.assign(window, { sounds: 0 })
    OscillatorNode.prototype.start = function (...a) { (window as unknown as { sounds: number }).sounds++; start.apply(this, a) }
  })
  const sounds = () => page.evaluate(() => (window as unknown as { sounds: number }).sounds)
  await open(browser, page, ['Мама'])
  await page.getByRole('button', { name: 'Почати гру' }).click()
  const last = page.locator('.line', { hasText: 'Шлакоблокунь' }).getByRole('button')
  await last.first().click()
  await expect(page.locator('.options li')).toHaveCount(4)
  expect(await sounds()).toBe(0)
  await page.getByRole('button', { name: 'Пульт' }).click()
  await page.getByRole('button', { name: 'Звуки: ні' }).click()
  await page.getByRole('button', { name: 'Закрити' }).click()
  await page.getByRole('button', { name: 'Пропустити' }).click()
  await expect.poll(sounds).toBeGreaterThan(0)
})
