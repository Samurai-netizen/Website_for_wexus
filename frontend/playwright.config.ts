import { defineConfig } from '@playwright/test'

// E2E-тест сквозного сценария (T-10). Запускается против работающего стенда:
//   docker compose up  →  E2E_BASE_URL=http://localhost:8081 npm run e2e
export default defineConfig({
  testDir: 'tests/e2e',
  timeout: 60_000,
  reporter: [['list']],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://127.0.0.1:5173',
    viewport: { width: 1440, height: 900 },
    locale: 'ru-RU',
    // Можно использовать уже установленный Chrome: CHROME_PATH=/usr/bin/google-chrome
    launchOptions: process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : {},
    screenshot: 'only-on-failure',
  },
})
