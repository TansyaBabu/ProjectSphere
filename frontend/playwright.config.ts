import { defineConfig } from '@playwright/test';

/**
 * Needs a running API with demo data on port 8080 (see README).
 * PLAYWRIGHT_CHROME can point to an installed Chrome instead of the bundled browser.
 */
export default defineConfig({
  testDir: 'e2e',
  fullyParallel: false,
  workers: 1,
  retries: process.env['CI'] ? 1 : 0,
  reporter: process.env['CI'] ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: process.env['E2E_URL'] ?? 'http://localhost:4200',
    trace: 'retain-on-failure',
    launchOptions: { executablePath: process.env['PLAYWRIGHT_CHROME'] },
  },
  webServer: process.env['E2E_URL']
    ? undefined
    : { command: 'npm start', url: 'http://localhost:4200', reuseExistingServer: true, timeout: 120_000 },
});
