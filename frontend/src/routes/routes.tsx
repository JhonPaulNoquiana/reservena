import type { RouteObject } from 'react-router';
import type { Environment } from '@/lib/env';
import { RootLayout } from '@/layouts/root-layout';
import { WelcomePage } from '@/pages/welcome-page';
import { NotFoundPage } from '@/pages/not-found-page';
import { ErrorPage } from '@/pages/error-page';

export function appRoutes(environment: Environment): RouteObject[] {
  return [
    {
      element: <RootLayout />,
      errorElement: <ErrorPage />,
      children: [
        { path: '/', element: <WelcomePage environment={environment} /> },
        { path: '*', element: <NotFoundPage /> },
      ],
    },
  ];
}
