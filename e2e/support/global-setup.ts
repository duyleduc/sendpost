import net from 'node:net';
import { env } from './env';

const TIMEOUT_MS = 120_000;

async function until(what: string, probe: () => Promise<boolean>): Promise<void> {
  const deadline = Date.now() + TIMEOUT_MS;
  let last = '';
  for (;;) {
    try {
      if (await probe()) return;
    } catch (e) {
      last = e instanceof Error ? e.message : String(e);
    }
    if (Date.now() > deadline) throw new Error(`${what} not ready after ${TIMEOUT_MS / 1000}s: ${last}`);
    await new Promise((r) => setTimeout(r, 500));
  }
}

function smtpGreets(host: string, port: number): Promise<boolean> {
  return new Promise((resolve, reject) => {
    const socket = net.connect({ host, port });
    socket.setTimeout(3000, () => {
      socket.destroy();
      reject(new Error('smtp greeting timeout'));
    });
    socket.once('data', (buf) => {
      socket.destroy();
      resolve(buf.toString().startsWith('220'));
    });
    socket.once('error', reject);
  });
}

// /readyz proves the HTTP server and the database, the greeting proves the SMTP listener.
export default async function globalSetup(): Promise<void> {
  await until(`${env.baseURL}/readyz`, async () => (await fetch(`${env.baseURL}/readyz`)).status === 200);
  await until(`smtp ${env.smtpHost}:${env.smtpPort}`, () => smtpGreets(env.smtpHost, env.smtpPort));
}
