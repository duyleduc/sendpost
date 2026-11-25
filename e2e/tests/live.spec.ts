import { expect, test } from '@playwright/test';
import { ApiSession } from '../support/api';
import { AUTH_STATE, unique } from '../support/env';
import { sendMail } from '../support/smtp';
import { waitForLive } from '../support/ui';

test.use({ storageState: AUTH_STATE });

test('a message sent over SMTP appears in the open inbox without a reload', async ({ page }) => {
  const admin = await ApiSession.admin();
  const project = await admin.createProject(unique('Live'));
  const cred = await admin.createCredential(project.id, 'live');

  await page.goto(`/projects/${project.id}`);
  const list = page.getByRole('complementary', { name: 'Messages' });
  await expect(list.getByText('No messages yet')).toBeVisible();
  // Send only once the stream is connected: the page does not poll.
  await waitForLive(page);

  const subject = unique('Welcome');
  await sendMail({
    username: cred.username,
    secret: cred.secret,
    subject,
    text: 'Click https://example.test/verify?t=1'
  });

  await expect(list.getByText(subject)).toBeVisible();
  await expect(list.getByText('No messages yet')).toHaveCount(0);

  await list.getByText(subject).click();
  await expect(page).toHaveURL(/\/messages\/\d+$/);
  await expect(page.getByRole('heading', { level: 1, name: subject })).toBeVisible();
  await expect(page.getByText('Click https://example.test/verify?t=1')).toBeVisible();
});
