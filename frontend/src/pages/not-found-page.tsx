import { Link } from 'react-router';

export function NotFoundPage() {
  return (
    <main id="main" className="fallback" tabIndex={-1}>
      <h1>This page isn’t here.</h1>
      <p>Let’s get you back to ReserveNa.</p>
      <Link to="/">Return home</Link>
    </main>
  );
}
