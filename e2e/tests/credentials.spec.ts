import { expect, test } from '@playwright/test';
import { AUTH_STATE, unique } from '../support/env';
import { sendMail } from '../support/smtp';
import { ApiSession } from '../support/api';

test.use({ storageState: AUTH_STATE });

test('admin creates a project and an SMTP credential that can send', async ({ page }) => {
  const name = unique('Billing');
  await page.goto('/projects/new');
  await page.getByLabel('Project name').fill(name);
  await page.getByRole('button', { name: 'Create project' }).click();

  await expect(page).toHaveURL(/\/projects\/\d+\/settings$/);
  await expect(page.getByRole('heading', { level: 1, name })).toBeVisible();
  const projectId = Number(/projects\/(\d+)\//.exec(page.url())?.[1]);

  await page.getByLabel('Label').first().fill('staging app');
  await page.getByRole('button', { name: 'Create credential' }).click();

  // The secret is shown once, in the env snippet.
  const snippet = page.getByTestId('env-snippet');
  await expect(snippet).toContainText('SMTP_PASSWORD=');
  const text = (await snippet.textContent()) ?? '';
  const username = /^SMTP_USERNAME=(.+)$/m.exec(text)?.[1];
  const secret = /^SMTP_PASSWORD=(.+)$/m.exec(text)?.[1];
  expect(username).toBeTruthy();
  expect(secret).toBeTruthy();
  await expect(page.getByRole('cell', { name: username! })).toBeVisible();

  // The credential works on the real SMTP port, and lands in this project only.
  const subject = unique('credential works');
  await sendMail({ username: username!, secret: secret!, subject });
  const admin = await ApiSession.admin();
  await expect
    .poll(async () => {
      const list = await admin.request<{ items: { subject: string }[] }>('GET', `/projects/${projectId}/messages`);
      return list.items.map((m) => m.subject);
    })
    .toContain(subject);
});
