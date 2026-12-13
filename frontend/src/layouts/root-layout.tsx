import { Link, Outlet } from 'react-router';

export function RootLayout() {
  return (
    <div className="app-shell">
      <a className="skip-link" href="#main">
        Skip to content
      </a>
      <header className="site-header">
        <Link className="wordmark" to="/" aria-label="ReserveNa home">
          Reserve<span>Na</span>
        </Link>
      </header>
      <Outlet />
      <footer className="site-footer">
        <span>Made for local connections.</span>
        <span>Cebu, Philippines</span>
      </footer>
    </div>
  );
}
