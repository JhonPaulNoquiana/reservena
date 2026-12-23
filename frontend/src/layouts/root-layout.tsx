import { Link, Outlet } from 'react-router';
import { Suspense } from 'react';
import { useAuth } from '@/features/auth/context';

export function RootLayout() {
  const { client, pending, session } = useAuth();
  return (
    <div className="app-shell">
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="site-header">
        <Link className="wordmark" to="/" aria-label="ReserveNa home">
          Reserve<span>Na</span>
        </Link>
        {client && !pending && (
          <nav aria-label="Account" className="account-nav">
            <Link to={session ? '/account' : '/login'}>
              {session ? 'Account' : 'Sign in'}
            </Link>
          </nav>
        )}
      </header>
      <Suspense
        fallback={
          <main id="main" className="fallback" tabIndex={-1}>
            <p role="status">Loading page…</p>
          </main>
        }
      >
        <Outlet />
      </Suspense>
      <footer className="site-footer">
        <span>Made for local connections.</span>
        <span>Cebu, Philippines</span>
      </footer>
    </div>
  );
}
