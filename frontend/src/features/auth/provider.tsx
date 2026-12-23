import { useQueryClient } from '@tanstack/react-query';
import type { Session, SupabaseClient } from '@supabase/supabase-js';
import { useEffect, useState, type PropsWithChildren } from 'react';
import type { Environment } from '@/lib/env';
import { AuthContext } from './context';

let provider: { url: string; client: Promise<SupabaseClient> } | undefined;

function getClient(config: NonNullable<Environment['auth']>) {
  if (provider?.url === config.url) return provider.client;
  const client = import('@supabase/supabase-js').then(({ createClient }) =>
    createClient(config.url, config.publishableKey, {
      auth: {
        flowType: 'pkce',
        detectSessionInUrl: false,
        autoRefreshToken: true,
        persistSession: true,
      },
    }),
  );
  provider = { url: config.url, client };
  return client;
}

export function AuthProvider({
  environment,
  children,
}: PropsWithChildren<{ environment: Environment }>) {
  const [client, setClient] = useState<SupabaseClient | null>(null);
  const [session, setSession] = useState<Session | null>(null);
  const [pending, setPending] = useState(environment.auth !== undefined);
  const [recovery, setRecovery] = useState(false);
  const queries = useQueryClient();

  useEffect(() => {
    if (!environment.auth) return;
    let active = true;
    let unsubscribe: (() => void) | undefined;
    let previous: string | undefined;
    void getClient(environment.auth).then(
      (loaded) => {
        if (!active) return;
        setClient(loaded);
        const {
          data: { subscription },
        } = loaded.auth.onAuthStateChange((event, next) => {
          if (!active) return;
          const user = next?.user.id;
          const changed = user !== previous;
          if (
            changed ||
            event === 'SIGNED_OUT' ||
            event === 'PASSWORD_RECOVERY'
          ) {
            void queries.cancelQueries({ queryKey: ['account'] });
            queries.removeQueries({ queryKey: ['account'] });
          }
          previous = user;
          setSession(next);
          setPending(false);
          if (event === 'PASSWORD_RECOVERY') setRecovery(true);
          else if (changed || event === 'SIGNED_OUT' || !next)
            setRecovery(false);
        });
        unsubscribe = () => subscription.unsubscribe();
      },
      () => {
        if (active) setPending(false);
      },
    );
    return () => {
      active = false;
      unsubscribe?.();
    };
  }, [environment.auth, queries]);

  return (
    <AuthContext.Provider
      value={{
        client,
        session,
        pending,
        recovery,
        endRecovery: () => setRecovery(false),
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
