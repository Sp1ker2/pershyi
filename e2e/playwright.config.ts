import { defineConfig } from '@playwright/test'

const port = process.env.PORT ?? '8241'
export default defineConfig({
  timeout: 90_000,
  workers: 3,
  fullyParallel: true,
  use: { baseURL: `http://localhost:${port}`, channel: process.env.CHANNEL, trace: 'retain-on-failure', launchOptions: { args: ['--mute-audio'] } },
  webServer: { command: `../gra -addr :${port}`, url: `http://localhost:${port}`, reuseExistingServer: false },
})
