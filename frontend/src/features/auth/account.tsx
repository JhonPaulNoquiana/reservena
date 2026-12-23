import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, Navigate, useNavigate } from 'react-router';
import type { Session } from '@supabase/supabase-js';
import { z } from 'zod';
import { Button } from '@/components/ui/button';
import { ApiError, createApiClient } from '@/lib/api-client';
import { useAuth } from './context';
import { AuthLayout } from './form';

const profileSchema = z.object({
  data: z.object({
    id: z.uuid(),
    display_name: z.string(),
    platform_capabilities: z.array(z.literal('super_admin')),
  }),
});
const membership = z.object({
  business_id: z.uuid(),
  business_name: z.string(),
  role: z.enum(['owner', 'staff']),
  permissions: z.array(
    z.enum(['business:read', 'business:manage', 'payments:review']),
  ),
});
const membershipsSchema = z.object({ data: z.array(membership) });
const membershipSchema = z.object({ data: membership });

function status(error: unknown, code: number) {
  return error instanceof ApiError && error.status === code;
}

function SignOutButton() {
  const { client } = useAuth();
  const navigate = useNavigate();
  const queries = useQueryClient();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(false);
  if (!client) return null;
  const logout = async () => {
    setBusy(true);
    setFailed(false);
    await queries.cancelQueries({ queryKey: ['account'] });
    try {
      const { error } = await client.auth.signOut({ scope: 'local' });
      if (error) setFailed(true);
      else {
        queries.removeQueries({ queryKey: ['account'] });
        navigate('/login', { replace: true });
      }
    } catch {
      setFailed(true);
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="auth-logout">
      <Button
        type="button"
        variant="outline"
        disabled={busy}
        onClick={() => void logout()}
      >
        {busy ? 'Signing out…' : 'Sign out'}
      </Button>
      {failed && (
        <p className="auth-error" role="alert">
          Sign-out failed. Please try again.
        </p>
      )}
    </div>
  );
}

export function UnauthorizedPage() {
  const { session } = useAuth();
  return (
    <AuthLayout title="Access denied" brand={false}>
      <p>Your account does not have permission to view this information.</p>
      {session ? <SignOutButton /> : <Link to="/login">Sign in</Link>}
      <Link to="/">Return home</Link>
    </AuthLayout>
  );
}

function AccountData({
  session,
  apiBaseUrl,
}: {
  session: Session;
  apiBaseUrl: string;
}) {
  const [selected, setSelected] = useState<string>();
  const api = createApiClient(apiBaseUrl, session.access_token);
  const account = useQuery({
    queryKey: ['account', session.user.id, 'profile'],
    staleTime: 0,
    queryFn: async ({ signal }) => {
      let profile;
      try {
        profile = await api.request('/auth/me', profileSchema, { signal });
      } catch (error) {
        if (
          !(error instanceof ApiError) ||
          error.status !== 404 ||
          error.code !== 'profile_missing'
        )
          throw error;
        signal.throwIfAborted();
        profile = await api.request('/auth/profile/sync', profileSchema, {
          signal,
          method: 'POST',
        });
      }
      const memberships = await api.request(
        '/auth/memberships',
        membershipsSchema,
        { signal },
      );
      return { profile: profile.data, memberships: memberships.data };
    },
  });
  const allowed =
    account.data?.memberships.some(
      (access) => access.business_id === selected,
    ) === true;
  const scope = useQuery({
    queryKey: ['account', session.user.id, 'membership', selected],
    enabled: allowed,
    staleTime: 0,
    queryFn: ({ signal }) =>
      api.request('/auth/memberships/' + selected, membershipSchema, {
        signal,
      }),
  });

  if (status(account.error, 401) || status(scope.error, 401)) {
    return (
      <>
        <p role="alert">
          Your session is no longer valid. Sign out to sign in again.
        </p>
        <SignOutButton />
      </>
    );
  }
  if (status(account.error, 403))
    return <Navigate to="/unauthorized" replace />;
  if (account.isPending) return <p role="status">Loading your account…</p>;
  if (account.isError) {
    return (
      <>
        <p role="alert">Your account could not be loaded.</p>
        <Button onClick={() => void account.refetch()}>Try again</Button>
        <SignOutButton />
      </>
    );
  }

  return (
    <>
      <p className="account-name">{account.data.profile.display_name}</p>
      {account.data.profile.platform_capabilities.includes('super_admin') && (
        <p>Platform administrator</p>
      )}
      <section
        className="account-businesses"
        aria-labelledby="business-heading"
      >
        <h2 id="business-heading">Business access</h2>
        {account.data.memberships.length === 0 ? (
          <p>You do not have any business memberships yet.</p>
        ) : (
          <ul>
            {account.data.memberships.map((access) => (
              <li key={access.business_id}>
                <button
                  type="button"
                  onClick={() => setSelected(access.business_id)}
                  aria-pressed={selected === access.business_id}
                >
                  <span>{access.business_name}</span>
                  <span>{access.role === 'owner' ? 'Owner' : 'Staff'}</span>
                </button>
              </li>
            ))}
          </ul>
        )}
        {selected && (
          <div className="account-scope" aria-live="polite">
            {scope.isFetching ? (
              <p>Checking business access…</p>
            ) : scope.isError ? (
              <p role="alert">
                This business is unavailable or your access has changed.
              </p>
            ) : scope.data && allowed ? (
              <p>
                {scope.data.data.business_name} access confirmed
                {scope.data.data.permissions.includes('payments:review')
                  ? ', including payment review.'
                  : '.'}
              </p>
            ) : null}
          </div>
        )}
      </section>
      <SignOutButton />
    </>
  );
}

export function AccountPage({ apiBaseUrl }: { apiBaseUrl: string }) {
  const { client, session, pending, recovery } = useAuth();
  if (client && !pending && !session) return <Navigate replace to="/login" />;
  if (session && recovery) return <Navigate replace to="/reset-password" />;
  return (
    <AuthLayout title="Your account" brand={false}>
      {pending ? (
        <p role="status">Restoring your session…</p>
      ) : session ? (
        <AccountData
          key={session.user.id}
          apiBaseUrl={apiBaseUrl}
          session={session}
        />
      ) : (
        <p role="status">Account access is unavailable in this environment.</p>
      )}
    </AuthLayout>
  );
}
