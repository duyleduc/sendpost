// Connection settings. `make e2e` exports all of these; the defaults match a
// stack started by hand with HTTP_PORT=18080 SMTP_PORT=11025.

function required(name: string, fallback?: string): string {
  const value = process.env[name] ?? fallback;
  if (!value) throw new Error(`${name} is not set`);
  return value;
}

export const env = {
  baseURL: required('E2E_BASE_URL', 'http://localhost:18080'),
  smtpHost: required('E2E_SMTP_HOST', 'localhost'),
  smtpPort: Number(required('E2E_SMTP_PORT', '11025')),
  // The bootstrap administrator (ADMIN_EMAIL and ADMIN_PASSWORD of the stack).
  adminEmail: required('E2E_ADMIN_EMAIL', 'admin@e2e.test'),
  adminBootstrapPassword: required('E2E_ADMIN_PASSWORD', 'bootstrap-admin-password'),
  // What the first journey changes the bootstrap password to.
  adminPassword: 'e2e-admin-new-password-1'
} as const;

/** A name that is unique per call, so journeys never collide on shared stack state. */
export function unique(prefix: string): string {
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`;
}

export const AUTH_STATE = '.auth/admin.json';
