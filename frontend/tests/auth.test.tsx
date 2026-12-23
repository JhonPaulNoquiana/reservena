import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { StrictMode } from 'react';
import { createMemoryRouter, RouterProvider } from 'react-router';
import type { AuthChangeEvent, Session } from '@supabase/supabase-js';
import { Providers } from '@/app/providers';
import { appRoutes } from '@/routes/routes';
import type { Environment } from '@/lib/env';

const subject = '00000000-0000-4000-8000-000000000501';
const other = '00000000-0000-4000-8000-000000000502';
const first = '00000000-0000-4000-8000-000000000510';
const second = '00000000-0000-4000-8000-000000000511';
const ownSession = {
  access_token: 'fixture-access-value',
  user: { id: subject },
} as Session;
const profile = {
  id: subject,
  display_name: 'Fixture account',
  platform_capabilities: [],
};
const businesses = [
  {
    business_id: first,
    business_name: 'Sample Kitchen',
    role: 'owner',
    permissions: ['business:read', 'payments:review'],
  },
  {
    business_id: second,
    business_name: 'Sample Catering',
    role: 'staff',
    permissions: ['business:read'],
  },
];
const env: Environment = {
  apiBaseUrl: 'http://localhost:18080/api/v1',
  development: true,
  auth: {
    url: 'http://127.0.0.1:15432',
    publishableKey: 'sb_publishable_test_fixture',
  },
};

const provider = vi.hoisted(() => ({
  watchers: new Set<
    (event: AuthChangeEvent, current: Session | null) => void
  >(),
  current: null as Session | null,
  pauseInitial: false,
  auth: {
    onAuthStateChange: vi.fn(),
    signInWithPassword: vi.fn(),
    signUp: vi.fn(),
    resetPasswordForEmail: vi.fn(),
    exchangeCodeForSession: vi.fn(),
    updateUser: vi.fn(),
    signOut: vi.fn(),
  },
}));
vi.mock('@supabase/supabase-js', () => ({
  createClient: () => ({ auth: provider.auth }),
}));

function notify(event: AuthChangeEvent, current: Session | null) {
  provider.current = current;
  provider.watchers.forEach((watcher) => watcher(event, current));
}

function mount(path: string) {
  const router = createMemoryRouter(appRoutes(env), { initialEntries: [path] });
  render(
    <StrictMode>
      <Providers>
        <RouterProvider router={router} />
      </Providers>
    </StrictMode>,
  );
  return router;
}

function profileRequests() {
  return vi.fn(async (url: string) => {
    if (url.endsWith('/auth/me')) return Response.json({ data: profile });
    if (url.endsWith('/auth/memberships'))
      return Response.json({ data: businesses });
    const row = businesses.find((business) =>
      url.endsWith('/' + business.business_id),
    );
    return row
      ? Response.json({ data: row })
      : new Response(null, { status: 404 });
  });
}

async function fillLogin(user: ReturnType<typeof userEvent.setup>) {
  await user.type(
    await screen.findByLabelText('Email'),
    'fixture@example.invalid',
  );
  await user.type(
    screen.getByLabelText('Password', { exact: true }),
    'fixture-password',
  );
}

describe('account authentication routes', () => {
  beforeAll(async () => {
    await Promise.all([
      import('@/features/auth/account'),
      import('@/features/auth/callback'),
      import('@/features/auth/form'),
    ]);
  });

  beforeEach(() => {
    provider.current = null;
    provider.pauseInitial = false;
    provider.watchers.clear();
    for (const mock of Object.values(provider.auth)) mock.mockReset();
    provider.auth.onAuthStateChange.mockImplementation(
      (watcher: (event: AuthChangeEvent, current: Session | null) => void) => {
        provider.watchers.add(watcher);
        if (!provider.pauseInitial)
          queueMicrotask(() => {
            if (provider.watchers.has(watcher))
              watcher('INITIAL_SESSION', provider.current);
          });
        return {
          data: {
            subscription: {
              unsubscribe: () => provider.watchers.delete(watcher),
            },
          },
        };
      },
    );
    provider.auth.signOut.mockImplementation(async () => {
      notify('SIGNED_OUT', null);
      return { error: null };
    });
    vi.stubGlobal('fetch', profileRequests());
  });

  it('redirects guests to sign-in without issuing an account request', async () => {
    const router = mount('/account');
    await waitFor(() => expect(router.state.location.pathname).toBe('/login'));
    expect(
      await screen.findByRole('heading', { name: 'Sign in' }),
    ).toBeVisible();
    expect(fetch).not.toHaveBeenCalled();
  });

  it('labels invalid login fields and focuses the first one', async () => {
    mount('/login');
    const user = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: 'Sign in' }));
    const email = screen.getByLabelText('Email');
    expect(email).toHaveFocus();
    expect(email).toHaveAccessibleDescription('Enter a valid email address.');
    expect(
      screen.getByLabelText('Password', { exact: true }),
    ).toHaveAccessibleDescription('Enter your password.');
    expect(provider.auth.signInWithPassword).not.toHaveBeenCalled();
  });

  it('validates the registration password before sending it', async () => {
    mount('/register');
    const user = userEvent.setup();
    await user.type(
      await screen.findByLabelText('Email'),
      'fixture@example.invalid',
    );
    await user.type(
      screen.getByLabelText('Password', { exact: true }),
      'short',
    );
    await user.click(screen.getByRole('button', { name: 'Create account' }));
    expect(
      screen.getByLabelText('Password', { exact: true }),
    ).toHaveAccessibleDescription('Use at least 12 characters.');
    expect(provider.auth.signUp).not.toHaveBeenCalled();
  });

  it.each([undefined, 'user_already_exists'])(
    'provides the same verification guidance for registration result %s',
    async (code) => {
      provider.auth.signUp.mockResolvedValue({
        data: { session: null },
        error: code ? { code, status: 422 } : null,
      });
      mount('/register');
      const user = userEvent.setup();
      await fillLogin(user);
      await user.click(screen.getByRole('button', { name: 'Create account' }));
      expect(
        await screen.findByText(/Check your inbox for a verification link/),
      ).toBeVisible();
      expect(provider.auth.signUp).toHaveBeenCalledWith({
        email: 'fixture@example.invalid',
        password: 'fixture-password',
        options: { emailRedirectTo: window.location.origin + '/auth/callback' },
      });
    },
  );

  it('handles invalid credentials and unverified email without exposing provider text', async () => {
    provider.auth.signInWithPassword.mockResolvedValue({
      error: {
        code: 'email_not_confirmed',
        status: 400,
        message: 'private provider text',
      },
    });
    mount('/login');
    const user = userEvent.setup();
    await fillLogin(user);
    await user.click(screen.getByRole('button', { name: 'Sign in' }));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Sign-in failed.',
    );
    expect(screen.queryByText('private provider text')).toBeNull();
  });

  it('signs in successfully and signs out without exposing app state after logout', async () => {
    provider.auth.signInWithPassword.mockImplementation(async () => {
      notify('SIGNED_IN', ownSession);
      return { error: null };
    });
    mount('/login');
    const user = userEvent.setup();
    await fillLogin(user);
    await user.click(screen.getByRole('button', { name: 'Sign in' }));
    expect(await screen.findByText('Fixture account')).toBeVisible();
    expect(
      await screen.findByRole('button', { name: /Sample Kitchen/ }),
    ).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    expect(
      await screen.findByRole('heading', { name: 'Sign in' }),
    ).toBeVisible();
    expect(screen.queryByText('Fixture account')).toBeNull();
    expect(provider.auth.signOut).toHaveBeenCalledWith({ scope: 'local' });
  });

  it('uses a generic acknowledgement for recovery emails', async () => {
    provider.auth.resetPasswordForEmail.mockResolvedValue({ error: null });
    mount('/forgot-password');
    const user = userEvent.setup();
    await user.type(
      await screen.findByLabelText('Email'),
      'fixture@example.invalid',
    );
    await user.click(screen.getByRole('button', { name: 'Send reset link' }));
    expect(
      await screen.findByText(/If an account uses that email/),
    ).toBeVisible();
    expect(provider.auth.resetPasswordForEmail).toHaveBeenCalledWith(
      'fixture@example.invalid',
      { redirectTo: window.location.origin + '/auth/callback' },
    );
  });

  it('exchanges a recovery code once and only then displays the password update form', async () => {
    provider.auth.exchangeCodeForSession.mockImplementation(async () => {
      notify('PASSWORD_RECOVERY', ownSession);
      return { data: { session: ownSession }, error: null };
    });
    provider.auth.updateUser.mockResolvedValue({ error: null });
    mount(
      '/auth/callback?code=fixture-recovery-code&next=https://other.invalid',
    );
    const user = userEvent.setup();
    await user.type(
      await screen.findByLabelText('New password'),
      'fixture-new-password',
    );
    await user.click(screen.getByRole('button', { name: 'Update password' }));
    expect(await screen.findByText('Fixture account')).toBeVisible();
    expect(
      provider.auth.exchangeCodeForSession,
    ).toHaveBeenCalledExactlyOnceWith('fixture-recovery-code');
    expect(provider.auth.updateUser).toHaveBeenCalledWith({
      password: 'fixture-new-password',
    });
  });

  it('rejects ambiguous and invalid callback codes without trusting the destination', async () => {
    mount('/auth/callback?code=first&code=second&next=https://other.invalid');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'invalid or expired',
    );
    expect(provider.auth.exchangeCodeForSession).not.toHaveBeenCalled();
  });

  it('waits for restoration before rendering any protected account data', async () => {
    provider.pauseInitial = true;
    mount('/account');
    expect(await screen.findByText('Restoring your session…')).toHaveAttribute(
      'role',
      'status',
    );
    expect(fetch).not.toHaveBeenCalled();
    await waitFor(() => expect(provider.watchers.size).toBe(1));
    act(() => notify('INITIAL_SESSION', ownSession));
    expect(await screen.findByText('Fixture account')).toBeVisible();
    expect(fetch).toHaveBeenCalledWith(
      env.apiBaseUrl + '/auth/me',
      expect.objectContaining({
        headers: expect.objectContaining({
          Authorization: 'Bearer fixture-access-value',
        }),
        redirect: 'error',
      }),
    );
  });

  it('synchronizes a missing profile once for the authenticated subject', async () => {
    provider.current = ownSession;
    const request = vi.fn(async (url: string, init: RequestInit) => {
      if (init.signal?.aborted) throw new DOMException('Aborted', 'AbortError');
      if (url.endsWith('/auth/me')) {
        return Response.json({ code: 'profile_missing' }, { status: 404 });
      }
      if (url.endsWith('/auth/profile/sync'))
        return Response.json({ data: profile });
      return Response.json({ data: [] });
    });
    vi.stubGlobal('fetch', request);
    mount('/account');
    expect(await screen.findByText('Fixture account')).toBeVisible();
    const writes = request.mock.calls.filter(
      ([, init]) => init.method === 'POST',
    );
    expect(writes).toHaveLength(1);
    expect(writes[0]?.[0]).toBe(env.apiBaseUrl + '/auth/profile/sync');
    expect(writes[0]?.[1].body).toBeUndefined();
  });

  it('handles API expiry and forbidden profiles without replaying mutations', async () => {
    provider.current = ownSession;
    const fetchMock = vi
      .fn<(url: string, init: RequestInit) => Promise<Response>>()
      .mockImplementation(async () => new Response(null, { status: 401 }));
    vi.stubGlobal('fetch', fetchMock);
    mount('/account');
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'session is no longer valid',
    );
    const completed = fetchMock.mock.calls.filter(
      ([, init]) => !init.signal?.aborted,
    );
    expect(completed.map(([, init]) => init.method)).toEqual(['GET']);
    expect(
      fetchMock.mock.calls.some(([, init]) => init.method === 'POST'),
    ).toBe(false);
    expect(screen.queryByText('Fixture account')).toBeNull();
  });

  it('shows the forbidden page for a disabled application profile', async () => {
    provider.current = ownSession;
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(new Response(null, { status: 403 })),
    );
    mount('/account');
    expect(
      await screen.findByRole('heading', { name: 'Access denied' }),
    ).toBeVisible();
  });

  it('isolates business details on switch and clears identity data on subject change', async () => {
    provider.current = ownSession;
    let respond: (value: Response) => void = () => {};
    const fallback = profileRequests();
    vi.stubGlobal(
      'fetch',
      vi.fn((url: string, init: RequestInit) => {
        const headers = init.headers as Record<string, string>;
        if (headers.Authorization === 'Bearer other-fixture-value') {
          return Promise.resolve(
            Response.json({
              data: url.endsWith('/auth/me')
                ? { ...profile, id: other, display_name: 'Other account' }
                : [],
            }),
          );
        }
        if (url.endsWith('/' + second))
          return new Promise<Response>((resolve) => {
            respond = resolve;
          });
        return fallback(url);
      }),
    );
    mount('/account');
    const user = userEvent.setup();
    await user.click(
      await screen.findByRole('button', { name: /Sample Kitchen/ }),
    );
    expect(
      await screen.findByText(/Sample Kitchen access confirmed/),
    ).toBeVisible();
    await user.click(screen.getByRole('button', { name: /Sample Catering/ }));
    expect(screen.queryByText(/Sample Kitchen access confirmed/)).toBeNull();
    await waitFor(() =>
      expect(screen.getByText(/Checking business access/)).toBeVisible(),
    );
    act(() => respond(Response.json({ data: businesses[1] })));
    expect(
      await screen.findByText(/Sample Catering access confirmed/),
    ).toBeVisible();
    act(() =>
      notify('SIGNED_IN', {
        ...ownSession,
        access_token: 'other-fixture-value',
        user: { ...ownSession.user, id: other },
      }),
    );
    expect(await screen.findByText('Other account')).toBeVisible();
    expect(screen.queryByText(/Sample Catering/)).toBeNull();
  });
});
