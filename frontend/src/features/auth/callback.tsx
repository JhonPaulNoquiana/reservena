import { useEffect, useRef, useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router';
import { useAuth } from './context';
import { AuthLayout } from './form';

export function AuthCallback() {
  const { client, pending } = useAuth();
  const { search } = useLocation();
  const navigate = useNavigate();
  const [failed, setFailed] = useState(false);
  const exchange = useRef<Promise<void> | null>(null);

  useEffect(() => {
    if (pending) return;
    if (!client) {
      if (window.location.pathname === '/auth/callback') {
        window.history.replaceState(window.history.state, '', '/auth/callback');
      }
      return;
    }
    if (!exchange.current) {
      const params = new URLSearchParams(search);
      const code = params.get('code');
      const flowId = params.get('sb_flow_id');
      if (window.location.pathname === '/auth/callback') {
        window.history.replaceState(window.history.state, '', '/auth/callback');
      }
      exchange.current = (async () => {
        if (
          !code ||
          params.getAll('code').length !== 1 ||
          params.getAll('sb_flow_id').length > 1 ||
          !/^[a-zA-Z0-9_-]{1,512}$/.test(code) ||
          params.has('error')
        ) {
          throw new Error('Invalid verification link');
        }
        const { data, error } = flowId
          ? await client.auth.exchangeCodeForSession(code, { flowId })
          : await client.auth.exchangeCodeForSession(code);
        if (error || !data.session) throw new Error('Verification failed');
      })();
    }
    let active = true;
    void exchange.current.then(
      () => {
        if (active) navigate('/account', { replace: true });
      },
      () => {
        if (active) setFailed(true);
      },
    );
    return () => {
      active = false;
    };
  }, [client, navigate, pending, search]);

  return (
    <AuthLayout title="Verify your account">
      {(!pending && !client) || failed ? (
        <>
          <p role="alert">
            This link is invalid or expired. Use the same browser where you
            started, or request a new link.
          </p>
          <p className="auth-alternate">
            <Link to="/login">Back to sign in</Link> ·{' '}
            <Link to="/forgot-password">Reset password</Link>
          </p>
        </>
      ) : (
        <p role="status">Checking your link…</p>
      )}
    </AuthLayout>
  );
}
