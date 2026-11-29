import { expect, type Locator, type Page } from '@playwright/test';

/** Signs in through the login form and waits until the app shell is shown. */
export async function loginViaUI(page: Page, email: string, password: string): Promise<void> {
  await page.goto('/login');
  await page.getByLabel('Email').fill(email);
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  // Leave the form only once the session exists, or a following goto aborts the login request.
  await expect(page).not.toHaveURL(/\/login/);
}

/** The project navigation in the top bar. */
export function projectNav(page: Page): Locator {
  return page.getByRole('navigation', { name: 'Project' });
}

/** Waits for the inbox live stream to be connected, so a message sent next is not missed. */
export async function waitForLive(page: Page): Promise<void> {
  await expect(page.locator('[data-status="live"]')).toBeVisible();
}
