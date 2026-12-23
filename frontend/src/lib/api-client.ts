import { z } from 'zod';

export type ApiErrorKind =
  'http' | 'network' | 'timeout' | 'cancelled' | 'invalid_response';

export class ApiError extends Error {
  constructor(
    public readonly kind: ApiErrorKind,
    message: string,
    public readonly status?: number,
    public readonly code?: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

interface RequestOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  body?: unknown;
}

const problem = z.object({ code: z.string().max(100) });

export function createApiClient(baseUrl: string, accessToken?: string) {
  const base = new URL(baseUrl);
  if (
    accessToken &&
    (base.username ||
      base.password ||
      base.search ||
      base.hash ||
      !['http:', 'https:'].includes(base.protocol) ||
      (base.protocol === 'http:' &&
        !['localhost', '127.0.0.1', '[::1]'].includes(base.hostname)))
  ) {
    throw new Error('Authenticated requests require the configured HTTPS API.');
  }
  return {
    async request<T>(
      path: string,
      schema: z.ZodType<T>,
      options: RequestOptions = {},
    ): Promise<T> {
      if (!/^\/[a-zA-Z0-9_-]+(?:\/[a-zA-Z0-9_-]+)*$/.test(path)) {
        throw new Error('API paths must be relative resource paths.');
      }
      const destination = new URL(base.href.replace(/\/$/, '') + path);
      if (destination.origin !== base.origin) {
        throw new Error('API destination differs from the configured origin.');
      }
      const controller = new AbortController();
      let timedOut = false;
      const abort = () => controller.abort();
      if (options.signal?.aborted) controller.abort();
      else options.signal?.addEventListener('abort', abort, { once: true });
      const timeout = setTimeout(() => {
        timedOut = true;
        controller.abort();
      }, options.timeoutMs ?? 5000);
      try {
        const response = await fetch(destination.href, {
          method: options.method ?? 'GET',
          headers: {
            Accept: 'application/json',
            ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
            ...(options.body === undefined
              ? {}
              : { 'Content-Type': 'application/json' }),
          },
          signal: controller.signal,
          cache: 'no-store',
          credentials: 'omit',
          ...(accessToken ? { redirect: 'error' as const } : {}),
          ...(options.body === undefined
            ? {}
            : { body: JSON.stringify(options.body) }),
        });
        let data: unknown;
        try {
          data = await response.json();
        } catch {
          if (controller.signal.aborted)
            throw new DOMException('Aborted', 'AbortError');
          if (!response.ok)
            throw new ApiError(
              'http',
              'The server could not complete this request.',
              response.status,
            );
          throw new ApiError(
            'invalid_response',
            'The backend returned an invalid response.',
          );
        }
        if (!response.ok) {
          const parsed = problem.safeParse(data);
          throw new ApiError(
            'http',
            'The server could not complete this request.',
            response.status,
            parsed.success ? parsed.data.code : undefined,
          );
        }
        const parsed = schema.safeParse(data);
        if (!parsed.success)
          throw new ApiError(
            'invalid_response',
            'The backend returned an unexpected response.',
          );
        return parsed.data;
      } catch (error) {
        if (error instanceof ApiError) throw error;
        if (timedOut)
          throw new ApiError(
            'timeout',
            'The backend took too long to respond.',
          );
        if (controller.signal.aborted)
          throw new ApiError('cancelled', 'The request was cancelled.');
        throw new ApiError('network', 'The backend is unavailable.');
      } finally {
        clearTimeout(timeout);
        options.signal?.removeEventListener('abort', abort);
      }
    },
  };
}
