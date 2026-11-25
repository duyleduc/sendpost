import { expect, test } from '@playwright/test';
import { ApiSession } from '../support/api';
import { AUTH_STATE, unique } from '../support/env';
import { sendMail } from '../support/smtp';

test.use({ storageState: AUTH_STATE });

const PROBE_ORIGIN = 'http://remote-probe.test';

// The one behaviour API tests cannot prove: a browser rendering hostile mail
// neither runs its script nor fetches its remote content.
test('the HTML preview runs no script and loads no remote image', async ({ page, context }) => {
  const requested: string[] = [];
  await context.route(`${PROBE_ORIGIN}/**`, (route) => {
    requested.push(route.request().url());
    // A tiny valid GIF, so a load would be a real load and not a network error.
    return route.fulfill({
      contentType: 'image/gif',
      body: Buffer.from('R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7', 'base64')
    });
  });

  const admin = await ApiSession.admin();
  const project = await admin.createProject(unique('Sandbox'));
  const cred = await admin.createCredential(project.id, 'sandbox');
  const subject = unique('hostile');
  await sendMail({
    username: cred.username,
    secret: cred.secret,
    subject,
    text: 'plain fallback',
    html: `<!doctype html><html><body>
      <p id="marker">Rendered marker</p>
      <img id="remote" src="${PROBE_ORIGIN}/pixel.png" width="1" height="1">
      <img src="${PROBE_ORIGIN}/onerror.png" onerror="document.body.setAttribute('data-pwned', 'onerror')">
      <script>
        document.body.setAttribute('data-pwned', 'script');
        new Image().src = '${PROBE_ORIGIN}/script-beacon.png';
        try { window.parent.document.title = 'pwned'; } catch (e) {}
      </script>
    </body></html>`
  });

  await page.goto(`/projects/${project.id}`);
  await page.getByRole('complementary', { name: 'Messages' }).getByText(subject).click();

  // The HTML tab is the default for a message that has HTML.
  const preview = page.frameLocator('iframe[title="HTML preview"]');
  await expect(preview.locator('#marker')).toHaveText('Rendered marker');
  // The document finished loading, so a blocked request would have been attempted by now.
  await expect(preview.locator('body')).not.toHaveAttribute('data-pwned', /.+/);
  const frame = page.frames().find((f) => f !== page.mainFrame() && f.url().includes('/html'));
  expect(frame, 'preview frame').toBeTruthy();
  await frame!.waitForLoadState('load');
  await expect(preview.locator('body')).not.toHaveAttribute('data-pwned', /.+/);
  await expect(page).not.toHaveTitle('pwned');

  // Positive control: the same interceptor does see a request to the probe host that nothing
  // blocks (a plain navigation), so "never requested" cannot pass because the route pattern is
  // wrong. Anything the mail triggered would be in the list before this one.
  const control = await context.newPage();
  await control.goto(`${PROBE_ORIGIN}/control.png`);
  expect(requested).toEqual([`${PROBE_ORIGIN}/control.png`]);
});
