import { useState, type ReactNode } from 'react';
import { Navigate, Link, useNavigate } from 'react-router';
import { zodResolver } from '@hookform/resolvers/zod';
import { Eye, EyeOff } from 'lucide-react';
import { useForm, type UseFormRegisterReturn } from 'react-hook-form';
import { z } from 'zod';
import { Button } from '@/components/ui/button';
import { useAuth } from './context';
import './auth.css';

type Mode = 'login' | 'register' | 'forgot' | 'reset';

const messages = {
  login: [
    'Sign in',
    'Use your email and password to access your account.',
    'Sign in',
    'Signing in…',
  ],
  register: [
    'Create an account',
    'Verify your email before signing in.',
    'Create account',
    'Creating account…',
  ],
  forgot: [
    'Reset your password',
    'Enter the email you use for ReserveNa.',
    'Send reset link',
    'Sending link…',
  ],
  reset: [
    'Choose a new password',
    'Use at least 12 characters.',
    'Update password',
    'Updating password…',
  ],
} as const;

function schema(mode: Mode) {
  return z
    .object({
      email: z.string().trim(),
      password: z.string(),
    })
    .superRefine(({ email, password }, ctx) => {
      if (mode !== 'reset' && !z.email().max(254).safeParse(email).success) {
        ctx.addIssue({
          code: 'custom',
          path: ['email'],
          message: 'Enter a valid email address.',
        });
      }
      if (mode === 'login' && password.length === 0) {
        ctx.addIssue({
          code: 'custom',
          path: ['password'],
          message: 'Enter your password.',
        });
      }
      if ((mode === 'register' || mode === 'reset') && password.length < 12) {
        ctx.addIssue({
          code: 'custom',
          path: ['password'],
          message: 'Use at least 12 characters.',
        });
      }
      if (mode !== 'forgot' && password.length > 128) {
        ctx.addIssue({
          code: 'custom',
          path: ['password'],
          message: 'Use 128 characters or fewer.',
        });
      }
    });
}

export function AuthLayout({
  title,
  children,
  brand = true,
}: {
  title: string;
  children: ReactNode;
  brand?: boolean;
}) {
  return (
    <main
      id="main"
      tabIndex={-1}
      className={brand ? 'auth-layout' : 'auth-layout auth-layout-single'}
    >
      {brand && (
        <div className="auth-brand">
          <p className="auth-tagline">
            Book local.
            <br />
            Book easy.
          </p>
          <div className="accent-rule" aria-hidden="true" />
          <p lang="ceb" className="local-tagline">
            Ayaw nag hulat, ReserveNa!
          </p>
        </div>
      )}
      <section className="auth-content" aria-labelledby="auth-title">
        <h1 id="auth-title">{title}</h1>
        {children}
      </section>
    </main>
  );
}

function Password({
  field,
  error,
  mode,
}: {
  field: UseFormRegisterReturn;
  error: string | undefined;
  mode: Mode;
}) {
  const [visible, setVisible] = useState(false);
  return (
    <div className="auth-field">
      <label htmlFor="auth-password">
        {mode === 'reset' ? 'New password' : 'Password'}
      </label>
      <div className="auth-password">
        <input
          id="auth-password"
          type={visible ? 'text' : 'password'}
          autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
          maxLength={128}
          aria-invalid={error ? true : undefined}
          aria-describedby={
            error
              ? 'password-error'
              : mode === 'register'
                ? 'password-hint'
                : undefined
          }
          {...field}
        />
        <button
          type="button"
          onClick={() => setVisible(!visible)}
          aria-label={visible ? 'Hide password' : 'Show password'}
        >
          {visible ? (
            <EyeOff size={20} aria-hidden="true" />
          ) : (
            <Eye size={20} aria-hidden="true" />
          )}
        </button>
      </div>
      {error ? (
        <p className="auth-error" id="password-error">
          {error}
        </p>
      ) : mode === 'register' ? (
        <p id="password-hint">Use at least 12 characters.</p>
      ) : null}
    </div>
  );
}

function describeError(mode: Mode, code?: string, status?: number) {
  if (
    status === 429 ||
    code === 'over_email_send_rate_limit' ||
    code === 'over_request_rate_limit'
  )
    return 'Too many requests. Wait a minute and try again.';
  if (status === 0 || status === undefined || status >= 500)
    return 'Account access is temporarily unavailable. Check your connection and try again.';
  if (code === 'weak_password')
    return 'Choose a stronger password and try again.';
  if (code === 'same_password') return 'Choose a different password.';
  if (
    mode === 'login' &&
    (code === 'invalid_credentials' || code === 'email_not_confirmed')
  )
    return 'Sign-in failed. Check your email and password, and verify your email if you recently registered.';
  if (mode === 'reset' && (status === 401 || status === 403))
    return 'This recovery session expired. Request a new reset link.';
  return 'This request could not be completed. Check your details and try again.';
}

export function AuthForm({ mode }: { mode: Mode }) {
  const { client, session, pending, recovery, endRecovery } = useAuth();
  const navigate = useNavigate();
  const [notice, setNotice] = useState('');
  const [failure, setFailure] = useState('');
  const [title, description, action, busy] = messages[mode];
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(schema(mode)),
    defaultValues: { email: '', password: '' },
  });

  if (pending)
    return (
      <AuthLayout title={title}>
        <p role="status">Checking your session…</p>
      </AuthLayout>
    );
  if (!client)
    return (
      <AuthLayout title={title}>
        <p role="status">Account access is unavailable in this environment.</p>
        <Link to="/">Return home</Link>
      </AuthLayout>
    );
  if (mode === 'reset' && (!session || !recovery)) {
    return (
      <AuthLayout title={title}>
        <p role="status">
          Open a valid password reset link in this browser to continue.
        </p>
        <Link to="/forgot-password">Request a new link</Link>
      </AuthLayout>
    );
  }
  if (mode === 'login' && session && !recovery)
    return <Navigate to="/account" replace />;

  const submit = handleSubmit(async ({ email, password }) => {
    setFailure('');
    setNotice('');
    const callback = new URL('/auth/callback', window.location.origin).href;
    try {
      switch (mode) {
        case 'login': {
          const { error } = await client.auth.signInWithPassword({
            email,
            password,
          });
          if (error) setFailure(describeError(mode, error.code, error.status));
          else navigate('/account', { replace: true });
          break;
        }
        case 'register': {
          const { data, error } = await client.auth.signUp({
            email,
            password,
            options: { emailRedirectTo: callback },
          });
          if (data.session) await client.auth.signOut({ scope: 'local' });
          if (
            error &&
            !['user_already_exists', 'email_exists'].includes(error.code ?? '')
          ) {
            setFailure(describeError(mode, error.code, error.status));
          } else {
            reset();
            setNotice(
              'Check your inbox for a verification link if this address can be registered. Open the link in this browser.',
            );
          }
          break;
        }
        case 'forgot': {
          const { error } = await client.auth.resetPasswordForEmail(email, {
            redirectTo: callback,
          });
          if (error && error.code !== 'user_not_found')
            setFailure(describeError(mode, error.code, error.status));
          else {
            reset();
            setNotice(
              'If an account uses that email, we’ll send a reset link. Open it in this browser.',
            );
          }
          break;
        }
        case 'reset': {
          const { error } = await client.auth.updateUser({ password });
          if (error) setFailure(describeError(mode, error.code, error.status));
          else {
            endRecovery();
            navigate('/account', { replace: true });
          }
          break;
        }
      }
    } catch {
      setFailure(describeError(mode));
    }
  });

  return (
    <AuthLayout title={title}>
      <p className="auth-description">{description}</p>
      {notice ? (
        <p role="status" className="auth-notice">
          {notice}
        </p>
      ) : (
        <form
          noValidate
          onSubmit={submit}
          aria-busy={isSubmitting}
          className="auth-form"
        >
          {failure && (
            <p role="alert" className="auth-notice auth-error">
              {failure}
            </p>
          )}
          {mode !== 'reset' && (
            <div className="auth-field">
              <label htmlFor="auth-email">Email</label>
              <input
                id="auth-email"
                type="email"
                autoComplete={mode === 'login' ? 'username' : 'email'}
                maxLength={254}
                aria-invalid={errors.email ? true : undefined}
                aria-describedby={errors.email ? 'email-error' : undefined}
                {...register('email')}
              />
              {errors.email && (
                <p id="email-error" className="auth-error">
                  {errors.email.message}
                </p>
              )}
            </div>
          )}
          {mode !== 'forgot' && (
            <Password
              field={register('password')}
              error={errors.password?.message}
              mode={mode}
            />
          )}
          {mode === 'reset' && failure && (
            <Link to="/forgot-password">Request a new link</Link>
          )}
          <Button type="submit" disabled={isSubmitting} className="auth-submit">
            {isSubmitting ? busy : action}
          </Button>
          {mode === 'login' && (
            <Link className="auth-recovery" to="/forgot-password">
              Forgot password?
            </Link>
          )}
        </form>
      )}
      {mode === 'login' ? (
        <p className="auth-alternate">
          New to ReserveNa? <Link to="/register">Create an account</Link>
        </p>
      ) : mode !== 'reset' ? (
        <p className="auth-alternate">
          <Link to="/login">Back to sign in</Link>
        </p>
      ) : null}
    </AuthLayout>
  );
}
