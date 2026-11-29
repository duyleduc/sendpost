import { defineConfig, devices } from '@playwright/test';
import { env } from './support/env';

// One worker, no retries: the journeys share one stack, and a flaky test is
// fixed or deleted, never retried (docs/TEST_STRATEGY.md).
export default defineConfig({
  testDir: './tests',
  globalSetup: './support/global-setup.ts',
  fullyParallel: false,
  workers: 1,
  retries: 0,
  forbidOnly: !!process.env.CI,
  timeout: 30_000,
  expect: { timeout: 10_000 },
  reporter: process.env.CI
    ? [['list'], ['html', { open: 'never' }], ['junit', { outputFile: 'test-results/junit.xml' }]]
    : [['list'], ['html', { open: 'never' }]],
  outputDir: 'test-results',
  use: {
    baseURL: env.baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    video: 'retain-on-failure'
  },
  projects: [
    // The first journey consumes the bootstrap admin password and saves the signed in state.
    { name: 'bootstrap', testMatch: /bootstrap\.spec\.ts/, use: { ...devices['Desktop Chrome'] } },
    {
      name: 'journeys',
      testIgnore: /bootstrap\.spec\.ts/,
      dependencies: ['bootstrap'],
      use: { ...devices['Desktop Chrome'] }
    }
  ]
});
