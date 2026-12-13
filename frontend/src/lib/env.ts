import { z } from 'zod';

export interface Environment {
  apiBaseUrl: string;
  development: boolean;
}

export function parseEnvironment(
  raw: Record<string, unknown>,
  development: boolean,
): Environment {
  const unexpected = Object.keys(raw).some(
    (key) => key.startsWith('VITE_') && key !== 'VITE_API_BASE_URL',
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
  return { apiBaseUrl: url.href.replace(/\/$/, ''), development };
}
