import { expect, test } from '@playwright/test';
import { ApiSession } from '../support/api';
import { AUTH_STATE, unique } from '../support/env';
import { loginViaUI, projectNav } from '../support/ui';

test.describe('role limited UI', () => {
  let projectId: number;
  const viewerEmail = `${unique('viewer')}@e2e.test`;
  const viewerPassword = 'viewer-password-12345';

  test.beforeAll(async () => {
    const admin = await ApiSession.admin();
    const project = await admin.createProject(unique('Roles'));
    projectId = project.id;
    await admin.createReadyUser(viewerEmail, viewerPassword, 'viewer', projectId);
  });

  test('a viewer reads the inbox but has no settings or audit', async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await loginViaUI(page, viewerEmail, viewerPassword);
    await page.goto(`/projects/${projectId}`);

    // Anchor on a link that must be there, so the absence checks run after render.
    await expect(projectNav(page).getByRole('link', { name: 'Inbox' })).toBeVisible();
    await expect(projectNav(page).getByRole('link', { name: 'Activity' })).toBeVisible();
    await expect(projectNav(page).getByRole('link', { name: 'Settings' })).toHaveCount(0);
    await expect(projectNav(page).getByRole('link', { name: 'Audit' })).toHaveCount(0);
    await expect(page.getByRole('navigation', { name: 'Administration' })).toHaveCount(0);

    // Typing the address does not help either.
    await page.goto(`/projects/${projectId}/settings`);
    await expect(page.getByText('Only project owners can change the settings')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'SMTP credentials' })).toHaveCount(0);
    await context.close();
  });

  test('an administrator sees the settings of the same project', async ({ browser }) => {
    const context = await browser.newContext({ storageState: AUTH_STATE });
    const page = await context.newPage();
    await page.goto(`/projects/${projectId}`);
    await expect(projectNav(page).getByRole('link', { name: 'Settings' })).toBeVisible();
    await context.close();
  });
});
