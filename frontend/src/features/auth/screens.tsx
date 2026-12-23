import { lazy } from 'react';

export const AuthForm = lazy(() =>
  import('./form').then(({ AuthForm }) => ({ default: AuthForm })),
);
export const AuthCallback = lazy(() =>
  import('./callback').then(({ AuthCallback }) => ({ default: AuthCallback })),
);
export const AccountPage = lazy(() =>
  import('./account').then(({ AccountPage }) => ({ default: AccountPage })),
);
export const UnauthorizedPage = lazy(() =>
  import('./account').then(({ UnauthorizedPage }) => ({
    default: UnauthorizedPage,
  })),
);
