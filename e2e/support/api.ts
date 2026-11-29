// A small client for the native JSON API, used to arrange state (users, groups,
// projects) so a journey spends its UI steps on what it actually tests.
import { env } from './env';

const API = '/_/api/v1';

export interface Project {
  id: number;
  name: string;
  slug: string;
}

export interface Credential {
  id: number;
  username: string;
  secret: string;
}

export interface User {
  id: number;
  email: string;
}

export type Role = 'viewer' | 'member' | 'owner';

export class ApiSession {
  private constructor(
    private readonly cookie: string,
    private readonly csrf: string
  ) {}

  static async login(email: string, password: string): Promise<ApiSession> {
    const res = await fetch(env.baseURL + API + '/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password })
    });
    if (!res.ok) throw new Error(`login ${email}: ${res.status} ${await res.text()}`);
    const body = (await res.json()) as { csrf_token: string };
    const cookie = res.headers
      .getSetCookie()
      .map((c) => c.split(';')[0])
      .join('; ');
    return new ApiSession(cookie, body.csrf_token);
  }

  /** Signs in the administrator, whose bootstrap password the first journey has already changed. */
  static admin(): Promise<ApiSession> {
    return ApiSession.login(env.adminEmail, env.adminPassword);
  }

  async request<T>(method: string, path: string, body?: unknown, expected: number[] = [200, 201, 204]): Promise<T> {
    const headers: Record<string, string> = { Cookie: this.cookie };
    if (method !== 'GET') {
      headers['Content-Type'] = 'application/json';
      headers['X-CSRF-Token'] = this.csrf;
    }
    const res = await fetch(env.baseURL + API + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body)
    });
    const text = await res.text();
    if (!expected.includes(res.status)) throw new Error(`${method} ${path}: ${res.status} ${text}`);
    return (text ? JSON.parse(text) : undefined) as T;
  }

  createProject(name: string): Promise<Project> {
    return this.request('POST', '/projects', { name });
  }

  createCredential(projectId: number, label: string): Promise<Credential> {
    return this.request('POST', `/projects/${projectId}/credentials`, { label });
  }

  getPolicy(projectId: number): Promise<{ mode: string; allowlist: string[] }> {
    return this.request('GET', `/projects/${projectId}/policy`);
  }

  async changePassword(current: string, next: string): Promise<void> {
    await this.request('POST', '/auth/password', { current_password: current, new_password: next });
  }

  /**
   * Creates a user who can sign in right away: a new account must change its
   * initial password, so this does that first.
   */
  async createReadyUser(email: string, password: string, role: Role, projectId: number): Promise<User> {
    const initial = `${password}-initial`;
    const user = await this.request<User>('POST', '/users', { email, name: email, password: initial });
    const own = await ApiSession.login(email, initial);
    await own.changePassword(initial, password);

    const group = await this.request<{ id: number }>('POST', '/groups', { name: `g-${email}` });
    await this.request('PUT', `/groups/${group.id}/members/${user.id}`);
    await this.request('PUT', `/projects/${projectId}/groups/${group.id}`, { role });
    return user;
  }
}
