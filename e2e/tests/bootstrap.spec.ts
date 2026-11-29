import { expect, test } from '@playwright/test';
import { AUTH_STATE, env } from '../support/env';
import { loginViaUI } from '../support/ui';

// First journey: the administrator created from ADMIN_EMAIL and ADMIN_PASSWORD
// is forced to choose a new password before reaching anything else. Later
// journeys reuse the signed in state saved here.
test('bootstrap admin signs in and must change the password', async ({ page }) => {
  await page.goto('/projects/new');
  await expect(page).toHaveURL(/\/login\?next=/);

  await loginViaUI(page, env.adminEmail, env.adminBootstrapPassword);
  await expect(page).toHaveURL(/\/change-password$/);
  await expect(page.getByText('You must choose a new password')).toBeVisible();

  // The app stays closed until the password is changed.
  await page.goto('/projects/new');
  await expect(page).toHaveURL(/\/change-password$/);

  await page.getByLabel('Current password').fill(env.adminBootstrapPassword);
  await page.getByLabel('New password', { exact: true }).fill(env.adminPassword);
  await page.getByLabel('Repeat the new password').fill(env.adminPassword);
  await page.getByRole('button', { name: 'Change password' }).click();

  await expect(page).not.toHaveURL(/change-password|login/);
  await expect(page.getByRole('navigation', { name: 'Administration' })).toBeVisible();
  await page.context().storageState({ path: AUTH_STATE });
});
