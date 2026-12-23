import type { RouteObject } from 'react-router';
import type { Environment } from '@/lib/env';
import { RootLayout } from '@/layouts/root-layout';
import { WelcomePage } from '@/pages/welcome-page';
import { NotFoundPage } from '@/pages/not-found-page';
import { ErrorPage } from '@/pages/error-page';
import { AuthProvider } from '@/features/auth/provider';

import {
  AccountPage,
  AuthCallback,
  AuthForm,
  UnauthorizedPage,
} from '@/features/auth/screens';

export function appRoutes(environment: Environment): RouteObject[] {
  return [
    {
      element: (
        <AuthProvider environment={environment}>
          <RootLayout />
        </AuthProvider>
      ),
      errorElement: <ErrorPage />,
      children: [
        { path: '/', element: <WelcomePage environment={environment} /> },
        { path: '/login', element: <AuthForm key="login" mode="login" /> },
        {
          path: '/register',
          element: <AuthForm key="register" mode="register" />,
        },
        {
          path: '/forgot-password',
          element: <AuthForm key="forgot" mode="forgot" />,
        },
        {
          path: '/reset-password',
          element: <AuthForm key="reset" mode="reset" />,
        },
        { path: '/auth/callback', element: <AuthCallback /> },
        {
          path: '/account',
          element: <AccountPage apiBaseUrl={environment.apiBaseUrl} />,
        },
        { path: '/unauthorized', element: <UnauthorizedPage /> },
        { path: '*', element: <NotFoundPage /> },
      ],
    },
  ];
}
