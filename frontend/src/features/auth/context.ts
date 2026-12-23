import type { Session, SupabaseClient } from '@supabase/supabase-js';
import { createContext, useContext } from 'react';

interface AuthState {
  client: SupabaseClient | null;
  session: Session | null;
  pending: boolean;
  recovery: boolean;
  endRecovery: () => void;
}

export const AuthContext = createContext<AuthState>({
  client: null,
  session: null,
  pending: false,
  recovery: false,
  endRecovery: () => {},
});

export function useAuth() {
  return useContext(AuthContext);
}
