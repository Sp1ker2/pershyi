import { expect, test } from '@playwright/test'
import { open, right } from './table'

test('a round: press, answer, points for the right one and for the wrong one', async ({ browser, page }) => {
  const { phones } = await open(browser, page, ['Мама', 'Тато'])
  await page.getByRole('button', { name: 'Почати гру' }).click()
  const themes = await page.locator('.line h2').allTextContents()
  expect(themes).toHaveLength(6)
  const known = [...themes.keys()].filter((i) => !/Шлакоблокунь|Столиці світу|прапор|ця столиця|Хімічні знаки|автор книжки|Чия це/.test(themes[i]!))
  await expect(phones[0]!.getByText('Обирайте питання').or(phones[0]!.getByText(/^Обирає/))).toBeVisible()
  const chooser = (await phones[0]!.getByText('Обирайте питання').isVisible()) ? phones[0]! : phones[1]!
  const other = chooser === phones[0] ? phones[1]! : phones[0]!
  await chooser.locator('.themes > div').nth(known[0]!).getByRole('button').first().click()
  const question = (await page.locator('.question h1').textContent())!
  await expect(chooser.locator('.buzzer.go')).toBeVisible({ timeout: 1000 }) // nobody waits until it has been read

  await other.locator('.buzzer').dispatchEvent('pointerdown')
  await other.getByLabel('Ваша відповідь').fill('щось не те')
  await other.getByRole('button', { name: 'Відповісти' }).click()
  await expect(other.locator('header output')).toHaveText('−100')
  await expect(other.getByRole('button', { name: 'Ви вже відповідали' })).toBeDisabled()

  await chooser.locator('.buzzer').dispatchEvent('pointerdown')
  await chooser.getByLabel('Ваша відповідь').fill(right(question)!.toLowerCase())
  await chooser.getByRole('button', { name: 'Відповісти' }).click()
  await expect(chooser.locator('header output')).toHaveText('100')
  await expect(page.locator('.answer')).toHaveText(right(question)!)
})

test('a phone that was closed comes back to its place', async ({ browser, page }) => {
  const { phones } = await open(browser, page, ['Мама', 'Тато'])
  await page.getByRole('button', { name: 'Пульт' }).click()
  await page.getByRole('button', { name: 'Мама: плюс 100' }).click()
  await page.getByRole('button', { name: 'Закрити' }).click()
  await page.getByRole('button', { name: 'Почати гру' }).click()
  await expect(phones[0]!.locator('header')).toContainText('Мама')
  await phones[0]!.reload()
  await expect(phones[0]!.locator('header')).toContainText('Мама')
  await expect(phones[0]!.getByText('Як вас звати?')).toBeHidden()
})

test('a phone that has played is known: in another game the QR code is enough', async ({ browser, page }) => {
  const { phones } = await open(browser, page, ['Мама'])
  const phone = phones[0]!
  await page.evaluate(() => localStorage.clear()) // as if it were another laptop
  await page.goto('/')
  await page.reload()
  await page.getByRole('button', { name: 'Нова гра на цьому екрані' }).click()
  await expect(page.getByRole('img', { name: /QR-код/ })).toBeVisible()
  await phone.goto(`/#/${/(\d{4})$/.exec(page.url())![1]}`)
  await phone.reload()
  await expect(phone.getByText('Ви в грі!')).toBeVisible()
  await expect(page.locator('.crowd li')).toContainText(['Мама'])

  // Somebody else has taken the phone.
  await phone.getByRole('button', { name: 'Це не я' }).click()
  await expect(phone.getByRole('alert')).toHaveCount(0)
  await phone.getByLabel('Як вас звати?').fill('Бабуся')
  await phone.getByRole('button', { name: 'Граю!' }).click()
  await expect(page.locator('.crowd li')).toContainText(['Бабуся'])
  await expect(page.locator('.crowd li')).toHaveCount(1)
})

test('own questions fall out first, and mistakes in them are named', async ({ browser, page }) => {
  await open(browser, page, ['Оля'])
  await page.getByRole('button', { name: 'Свої питання' }).click()
  const text = page.getByLabel('Текст питань')
  await text.fill('# Наша дача\nСкільки яблунь? = 7')
  await page.getByRole('button', { name: 'Додати' }).click()
  await expect(page.getByRole('alert')).toContainText('питань 1, а треба 6')
  await text.fill(`# Наша дача\n${'Скільки яблунь? = 7 / сім\n'.repeat(6)}`)
  await page.getByRole('button', { name: 'Додати' }).click()
  await expect(page.getByRole('status')).toContainText('Додано 1 тему')
  await page.getByRole('button', { name: 'Закрити' }).click()
  await page.getByRole('button', { name: 'Почати гру' }).click()
  await expect(page.getByRole('heading', { name: 'Наша дача' })).toBeVisible()
})

for (const [width, height] of [[320, 568], [390, 844], [844, 390], [768, 1024], [1280, 720], [1920, 1080]] as const)
  for (const theme of ['dark', 'light'])
    test(`nothing sticks out at ${width}×${height}, ${theme}`, async ({ browser, page }) => {
      await page.addInitScript((t) => localStorage.setItem('theme', t), theme)
      const { phones } = await open(browser, page, ['Олександра-Мар', 'Тато'])
      const fits = async (what: string) => {
        for (const p of [page, phones[0]!]) {
          await p.setViewportSize({ width, height })
          expect(await p.evaluate(() => document.documentElement.scrollWidth - innerWidth), what).toBeLessThanOrEqual(0)
        }
      }
      await fits('lobby')
      await page.getByRole('button', { name: 'Почати гру' }).click()
      await fits('board')
      await page.locator('.line', { hasText: 'Шлакоблокунь' }).getByRole('button').last().click()
      await expect(phones[0]!.locator('.word').first()).toBeVisible()
      await fits('choice')
    })
