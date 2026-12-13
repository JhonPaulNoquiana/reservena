import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { createBrowserRouter, RouterProvider } from 'react-router';
import '@/styles/globals.css';
import { Providers } from '@/app/providers';
import { ErrorBoundary } from '@/components/shared/error-boundary';
import { parseEnvironment } from '@/lib/env';
import { appRoutes } from '@/routes/routes';

const root = document.getElementById('root');
if (!root) throw new Error('Application root is missing.');

try {
  const environment = parseEnvironment(import.meta.env, import.meta.env.DEV);
  const router = createBrowserRouter(appRoutes(environment));
  createRoot(root).render(
    <StrictMode>
      <ErrorBoundary>
        <Providers>
          <RouterProvider router={router} />
        </Providers>
      </ErrorBoundary>
    </StrictMode>,
  );
} catch {
  // A safe message also covers configuration failure before React can mount.
  root.textContent =
    'ReserveNa could not start. Please contact the site operator.';
}
