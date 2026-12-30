import { expect, test, type APIResponse } from '@playwright/test'
import Ajv from 'ajv/dist/2020.js'
import { readFileSync } from 'node:fs'

const doc = JSON.parse(readFileSync('../web/public/docs/openapi.json', 'utf8'))
const ajv = new Ajv({ strict: false, validateFormats: false })
ajv.addSchema(doc, 'api')
const check = (at: string, data: unknown) => expect(ajv.validate({ $ref: `api#/${at}` }, data), `${at}: ${ajv.errorsText()} ${JSON.stringify(data).slice(0, 400)}`).toBe(true)

/** What the server says must be what the documentation promises. */
async function fits(r: APIResponse, code: number, path: string, verb = 'get') {
  expect(r.status(), await r.text()).toBe(code)
  const said = doc.paths[path][verb].responses[code]
  expect(said, `${verb} ${path} ${code} is not described`).toBeTruthy()
  const at = said.$ref?.slice(2) ?? `paths/${path.replaceAll('/', '~1')}/${verb}/responses/${code}`
  const data = await r.json()
  check(`${at}/content/application~1json/schema`, data)
  return data
}

test('a whole game by the description: a room, a television, players and orders', async ({ page, request, baseURL }) => {
  const { code, key } = await fits(await request.post('/api/rooms', { data: {} }), 200, '/api/rooms', 'post')
  const at = `/api/rooms/${code}`
  await fits(await request.get('/api/here'), 200, '/api/here')
  const join = (name: string) => request.post(`${at}/players`, { data: { name, face: 3 } })
  const { token } = await fits(await join('Оля'), 200, '/api/rooms/{code}/players', 'post')
  await fits(await join('Оля'), 409, '/api/rooms/{code}/players', 'post')
  await fits(await request.post('/api/rooms/1/players', { data: { name: 'Ні' } }), 404, '/api/rooms/{code}/players', 'post')

  const headers = { 'X-Key': key }
  const text = doc.paths['/api/rooms/{code}/pack'].post['x-samples']['питання.txt']
  expect(await fits(await request.post(`${at}/pack`, { headers, data: text }), 200, '/api/rooms/{code}/pack', 'post')).toEqual({ themes: 1, finals: 0 })
  await fits(await request.post(`${at}/pack`, { headers, data: '# Лише тема\nодне = питання' }), 422, '/api/rooms/{code}/pack', 'post')
  await fits(await request.post(`${at}/pack`, { headers: { 'X-Key': 'чужий'.length.toString() }, data: text }), 403, '/api/rooms/{code}/pack', 'post')

  const { screen, number } = await fits(await request.post('/api/screens'), 200, '/api/screens', 'post')
  const ask = () => request.get('/api/screens', { headers: { 'X-Screen': screen } })
  expect(await fits(await ask(), 200, '/api/screens')).toEqual({})
  expect((await fits(await request.get(`${at}/screens`, { headers }), 200, '/api/rooms/{code}/screens')).numbers).toContain(number)
  await fits(await request.post(`${at}/screens`, { headers, data: { number } }), 200, '/api/rooms/{code}/screens', 'post')
  expect(await fits(await ask(), 200, '/api/screens')).toEqual({ code, key })
  await fits(await ask(), 404, '/api/screens')

  // The orders are those of the description: a player chooses a question, presses the button and types.
  await page.goto('/docs/')
  const states = await page.evaluate(async ({ url, token, key }) => {
    const seen: any[] = []
    const open = (hello: object) => new Promise<WebSocket>((done) => {
      const ws = new WebSocket(url)
      ws.onopen = () => { ws.send(JSON.stringify(hello)); done(ws) }
      ws.onmessage = (e) => seen.push(JSON.parse(e.data))
    })
    const until = async (phase: string) => { for (let i = 0; i < 100 && seen.at(-1)?.phase !== phase; i++) await new Promise((r) => setTimeout(r, 50)) }
    const host = await open({ key }), player = await open({ token })
    const say = (ws: WebSocket, order: object) => ws.send(JSON.stringify(order))
    await until('lobby')
    say(host, { do: 'rounds', a: 1 }); say(host, { do: 'start' }); await until('board')
    for (let b = 0; b < 6; b++) { // one of them may be a cat in a bag
      const row = seen.at(-1).board.findIndex((r: any) => r.cells[b])
      say(player, { do: 'choose', a: row, b }); await until('buzz')
      if (seen.at(-1).phase === 'buzz') break
      say(host, { do: 'skip' }); await until('board')
    }
    say(player, { do: 'press' }); await until('answer')
    say(player, { do: 'type', text: 'не знаю' }); await until('reveal')
    say(host, { do: 'skip', text: 'reveal' }); await until('board')
    return seen
  }, { url: `${baseURL!.replace('http', 'ws')}${at}/ws`, token, key })
  for (const s of states) check('components/schemas/State', s)
  expect(new Set(states.map((s) => s.phase))).toEqual(expect.objectContaining(new Set(['lobby', 'board', 'buzz', 'answer', 'reveal'])))
})

test('a request can be sent from the page of the documentation', async ({ page }) => {
  const wrong: string[] = []
  page.on('pageerror', (e) => wrong.push(e.message))
  await page.goto('/')
  await page.getByRole('link', { name: 'API для своїх екранів і кнопок' }).click()
  const wait = page.locator('#wait')
  await wait.getByText('Спробувати').click()
  await wait.getByRole('button', { name: 'Надіслати' }).click()
  await expect(wait.locator('.answer .ok')).toHaveText(/^200 /)
  const { screen } = JSON.parse(await wait.locator('.answer pre').innerText())
  const ask = page.locator('#ask')
  await ask.getByText('Спробувати').click()
  await ask.getByLabel('X-Screen').fill(screen)
  await ask.getByRole('button', { name: 'Надіслати' }).click()
  await expect(ask.locator('.answer .ok')).toHaveText(/^200 /)
  for (const width of [320, 768, 1440]) {
    await page.setViewportSize({ width, height: 800 })
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0)
  }
  expect(wrong).toEqual([])
})
