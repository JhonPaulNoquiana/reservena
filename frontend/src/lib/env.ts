import { z } from 'zod';

export interface Environment {
  apiBaseUrl: string;
  development: boolean;
  auth?: { url: string; publishableKey: string };
}

const publicKeys = new Set([
  'VITE_API_BASE_URL',
  'VITE_SUPABASE_URL',
  'VITE_SUPABASE_PUBLISHABLE_KEY',
]);

export function parseEnvironment(
  raw: Record<string, unknown>,
  development: boolean,
): Environment {
  const unexpected = Object.keys(raw).some(
    (key) => key.startsWith('VITE_') && !publicKeys.has(key),
  );
  const value =
    raw.VITE_API_BASE_URL ??
    (development ? 'http://localhost:8080/api/v1' : undefined);
  const parsed = z.url().safeParse(value);
  if (unexpected || !parsed.success) {
    throw new Error(
      'Public environment configuration is invalid. Check VITE_API_BASE_URL.',
    );
  }
  const url = new URL(parsed.data);
  if (
    !['http:', 'https:'].includes(url.protocol) ||
    url.username ||
    url.password ||
    url.search ||
    url.hash ||
    (!development && url.protocol !== 'https:')
  ) {
    throw new Error(
      'VITE_API_BASE_URL must be an HTTP(S) URL without credentials, query or fragment; production requires HTTPS.',
    );
  }
  const environment: Environment = {
    apiBaseUrl: url.href.replace(/\/$/, ''),
    development,
  };
  const provider = raw.VITE_SUPABASE_URL;
  const key = raw.VITE_SUPABASE_PUBLISHABLE_KEY;
  if (development && !provider && !key) return environment;
  const parsedProvider = z.url().safeParse(provider);
  if (
    !parsedProvider.success ||
    typeof key !== 'string' ||
    !/^sb_publishable_[\w-]{10,250}$/.test(key)
  ) {
    throw new Error(
      'Configure VITE_SUPABASE_URL and VITE_SUPABASE_PUBLISHABLE_KEY.',
    );
  }
  const auth = new URL(parsedProvider.data);
  const local = development && isLoopback(auth.hostname);
  const hosted =
    auth.protocol === 'https:' &&
    /^[a-z0-9-]+\.supabase\.co$/.test(auth.hostname) &&
    !auth.port;
  if (
    (!hosted && !(local && ['http:', 'https:'].includes(auth.protocol))) ||
    auth.username ||
    auth.password ||
    auth.search ||
    auth.hash ||
    auth.pathname !== '/' ||
    (url.protocol !== 'https:' && !(development && isLoopback(url.hostname)))
  ) {
    throw new Error('Auth requires approved Supabase and API origins.');
  }
  environment.auth = { url: auth.origin, publishableKey: key };
  return environment;
}

function isLoopback(hostname: string) {
  return ['localhost', '127.0.0.1', '[::1]'].includes(hostname);
}
