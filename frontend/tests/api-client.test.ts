import { z } from 'zod';
import { createApiClient } from '@/lib/api-client';

const api = createApiClient('http://localhost:8080/api/v1');
const schema = z.object({ status: z.literal('ok') });

describe('central API client', () => {
  it('validates successful JSON and sends no credentials', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(new Response('{"status":"ok"}'));
    vi.stubGlobal('fetch', fetchMock);
    expect(await api.request('/health', schema)).toEqual({ status: 'ok' });
    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/health',
      expect.objectContaining({ credentials: 'omit', cache: 'no-store' }),
    );
  });
  it.each(['not json', '{"status":"down"}', 'null'])(
    'rejects invalid successful response: %s',
    async (body) => {
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(body)));
      await expect(api.request('/health', schema)).rejects.toMatchObject({
        kind: 'invalid_response',
      });
    },
  );
  it('preserves safe structured HTTP status/code without leaking server details', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        new Response('{"code":"unavailable","detail":"private detail"}', {
          status: 503,
        }),
      ),
    );
    await expect(api.request('/health', schema)).rejects.toMatchObject({
      kind: 'http',
      status: 503,
      code: 'unavailable',
      message: 'The server could not complete this request.',
    });
  });
  it('handles non-JSON HTTP errors', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          new Response('<html>bad gateway</html>', { status: 502 }),
        ),
    );
    await expect(api.request('/health', schema)).rejects.toMatchObject({
      kind: 'http',
      status: 502,
    });
  });
  it('does not retry a failed non-idempotent request', async () => {
    const fetchMock = vi
      .fn()
      .mockRejectedValue(new TypeError('network detail'));
    vi.stubGlobal('fetch', fetchMock);
    await expect(
      api.request('/example', schema, {
        method: 'POST',
        body: { example: true },
      }),
    ).rejects.toMatchObject({ kind: 'network' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
  it('aborts a request at its timeout', async () => {
    vi.useFakeTimers();
    vi.stubGlobal(
      'fetch',
      (_url: string, init: RequestInit) =>
        new Promise((_resolve, reject) => {
          init.signal?.addEventListener('abort', () =>
            reject(new DOMException('Aborted', 'AbortError')),
          );
        }),
    );
    const result = expect(
      api.request('/health', schema, { timeoutMs: 50 }),
    ).rejects.toMatchObject({ kind: 'timeout' });
    await vi.advanceTimersByTimeAsync(50);
    await result;
  });
  it('supports caller cancellation', async () => {
    vi.stubGlobal(
      'fetch',
      (_url: string, init: RequestInit) =>
        new Promise((_resolve, reject) => {
          init.signal?.addEventListener('abort', () =>
            reject(new DOMException('Aborted', 'AbortError')),
          );
        }),
    );
    const controller = new AbortController();
    const result = expect(
      api.request('/health', schema, { signal: controller.signal }),
    ).rejects.toMatchObject({ kind: 'cancelled' });
    controller.abort();
    await result;
  });
  it('honors an already cancelled signal', async () => {
    vi.stubGlobal('fetch', (_url: string, init: RequestInit) =>
      init.signal?.aborted
        ? Promise.reject(new DOMException('Aborted', 'AbortError'))
        : Promise.resolve(new Response('{}')),
    );
    await expect(
      api.request('/health', schema, { signal: AbortSignal.abort() }),
    ).rejects.toMatchObject({ kind: 'cancelled' });
  });
  it.each([
    'https://other.invalid',
    '//other.invalid',
    '/../secret',
    '/%2F%2Fother.invalid',
    '/\\other.invalid',
  ])('rejects paths outside the configured API (%s)', async (path) => {
    await expect(api.request(path, schema)).rejects.toThrow(
      'API paths must be relative',
    );
  });
  it('attaches a token to the approved API and refuses redirects', async () => {
    const mocked = vi.fn().mockResolvedValue(Response.json({ status: 'ok' }));
    vi.stubGlobal('fetch', mocked);
    const authenticated = createApiClient(
      'https://api.example.invalid/api/v1',
      'fixture-access-value',
    );
    await authenticated.request('/auth/me', schema);
    expect(mocked).toHaveBeenCalledWith(
      'https://api.example.invalid/api/v1/auth/me',
      expect.objectContaining({
        headers: expect.objectContaining({
          Authorization: 'Bearer fixture-access-value',
        }),
        redirect: 'error',
      }),
    );
    expect(() =>
      createApiClient('http://api.example.invalid', 'fixture-access-value'),
    ).toThrow();
  });
});
