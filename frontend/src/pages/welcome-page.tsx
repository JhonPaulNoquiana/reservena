import { lazy, Suspense } from 'react';
import type { Environment } from '@/lib/env';

const DevelopmentStatus = import.meta.env.DEV
  ? lazy(() => import('@/features/health/development-status'))
  : null;

export function WelcomePage({ environment }: { environment: Environment }) {
  return (
    <main id="main" className="welcome" tabIndex={-1}>
      <section className="welcome-copy" aria-labelledby="welcome-title">
        <h1 id="welcome-title">
          Book local.
          <br /> Book easy.
        </h1>
        <div className="accent-rule" aria-hidden="true" />
        <p className="local-tagline" lang="ceb">
          Ayaw nag hulat, ReserveNa!
        </p>
        <p className="description">
          Connecting local businesses with their customers, one reservation at a
          time.
        </p>
      </section>
      {environment.development && DevelopmentStatus ? (
        <Suspense
          fallback={
            <p className="development-status" role="status">
              Loading connection check…
            </p>
          }
        >
          <DevelopmentStatus apiBaseUrl={environment.apiBaseUrl} />
        </Suspense>
      ) : null}
    </main>
  );
}
