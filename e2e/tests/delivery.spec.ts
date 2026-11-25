import { expect, test, type Dialog, type Page } from '@playwright/test';
import { ApiSession } from '../support/api';
import { AUTH_STATE, unique } from '../support/env';

test.use({ storageState: AUTH_STATE });

interface Answered {
  type: string;
  message: string;
}

/**
 * Clicks "Save policy" and answers the native confirm() it raises. The click
 * does not return until the dialog is handled, so the handler is registered first.
 */
async function savePolicyAnswering(page: Page, accept: boolean): Promise<Answered> {
  let seen: Answered | undefined;
  page.once('dialog', async (dialog: Dialog) => {
    seen = { type: dialog.type(), message: dialog.message() };
    if (accept) await dialog.accept();
    else await dialog.dismiss();
  });
  await page.getByRole('button', { name: 'Save policy' }).click();
  if (!seen) throw new Error('no confirmation dialog was shown');
  return seen;
}

// No transport is configured here, so even an accepted policy sends nothing.
test('saving a policy that can send real mail asks for confirmation first', async ({ page }) => {
  const admin = await ApiSession.admin();
  const project = await admin.createProject(unique('Delivery'));
  await page.goto(`/projects/${project.id}/settings`);

  await expect(page.getByRole('heading', { name: 'Policy' })).toBeVisible();
  await page.getByRole('radio', { name: /^Allow\./ }).check();
  await page.getByRole('textbox', { name: 'Allowlist' }).fill('qa@example.test');

  // First answer: cancel. Nothing is saved.
  const cancelled = await savePolicyAnswering(page, false);
  expect(cancelled.type).toBe('confirm');
  expect(cancelled.message).toContain('recipients on the allowlist receive REAL email');
  expect(cancelled.message).toContain('qa@example.test');
  await expect(page.getByText('Policy saved.')).toHaveCount(0);
  expect((await admin.getPolicy(project.id)).mode).toBe('capture');

  // Second answer: accept. The policy is saved.
  await savePolicyAnswering(page, true);
  await expect(page.getByText('Policy saved.')).toBeVisible();
  const saved = await admin.getPolicy(project.id);
  expect(saved.mode).toBe('allow');
  expect(saved.allowlist).toEqual(['qa@example.test']);
});

test('capture only needs no confirmation', async ({ page }) => {
  const admin = await ApiSession.admin();
  const project = await admin.createProject(unique('Capture'));
  await page.goto(`/projects/${project.id}/settings`);
  await expect(page.getByRole('heading', { name: 'Policy' })).toBeVisible();
  // An unexpected dialog would block the click and time the test out.
  page.once('dialog', (dialog) => {
    void dialog.dismiss();
    throw new Error(`capture mode must not ask for confirmation: ${dialog.message()}`);
  });
  await page.getByRole('button', { name: 'Save policy' }).click();
  await expect(page.getByText('Policy saved.')).toBeVisible();
});
