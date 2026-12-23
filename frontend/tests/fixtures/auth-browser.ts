/// <reference types="node" />
import { createHash } from 'node:crypto';
import {
  createServer,
  type IncomingMessage,
  type ServerResponse,
} from 'node:http';

// Browser QA only. Bind loopback and use synthetic identities and opaque fixture tokens.
const frontend = 'http://localhost:5173';
const callback = frontend + '/auth/callback';
const port = 15432;
const subject = '00000000-0000-4000-8000-000000000301';
const tenantA = '00000000-0000-4000-8000-000000000311';
const tenantB = '00000000-0000-4000-8000-000000000312';
const user = {
  id: subject,
  email: 'fixture@example.invalid',
  aud: 'authenticated',
  role: 'authenticated',
  email_confirmed_at: '2040-01-01T00:00:00Z',
  created_at: '2040-01-01T00:00:00Z',
  app_metadata: {},
  user_metadata: {},
};
const session = {
  user,
  access_token: 'fixture-only-browser-session',
  refresh_token: 'fixture-only-browser-refresh',
  expires_in: 3600,
  token_type: 'bearer',
};
const business = (id: string, name: string, role: 'owner' | 'staff') => ({
  business_id: id,
  business_name: name,
  role,
  permissions:
    role === 'owner'
      ? ['business:read', 'business:manage', 'payments:review']
      : ['business:read'],
});
const businesses = [
  business(tenantA, 'Fixture Kitchen', 'owner'),
  business(tenantB, 'Fixture Catering', 'staff'),
];
const messages = new Map<string, string>();
let password = 'fixture-password-1';

function send(res: ServerResponse, status: number, payload?: unknown) {
  res.writeHead(status, {
    'Content-Type': 'application/json',
    'Cache-Control': 'no-store',
  });
  res.end(payload === undefined ? undefined : JSON.stringify(payload));
}

async function body(req: IncomingMessage): Promise<Record<string, unknown>> {
  let content = '';
  for await (const chunk of req) {
    content += String(chunk);
    if (content.length > 4096) throw new Error('fixture body too large');
  }
  return JSON.parse(content);
}

createServer(async (req, res) => {
  const u = new URL(req.url ?? '/', 'http://localhost:' + port);
  res.setHeader('Access-Control-Allow-Origin', frontend);
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, OPTIONS');
  res.setHeader(
    'Access-Control-Allow-Headers',
    'Authorization, apikey, Content-Type, X-Client-Info, X-Supabase-Api-Version',
  );
  if (req.method === 'OPTIONS') return send(res, 204);
  const authorized =
    req.headers.authorization === 'Bearer ' + session.access_token;
  try {
    if (u.pathname === '/health' || u.pathname === '/api/v1/health')
      return send(res, 200, {
        data: { status: 'ok', service: 'reservena-api' },
        request_id: 'fixture-request',
      });
    if (u.pathname === '/auth/v1/token' && req.method === 'POST') {
      const input = await body(req);
      const grant = u.searchParams.get('grant_type');
      if (
        grant === 'password' &&
        input.email === user.email &&
        input.password === password
      )
        return send(res, 200, session);
      if (
        grant === 'pkce' &&
        typeof input.auth_code === 'string' &&
        typeof input.code_verifier === 'string'
      ) {
        const challenge = createHash('sha256')
          .update(input.code_verifier)
          .digest('base64url');
        if (messages.get(input.auth_code) === challenge) {
          messages.delete(input.auth_code);
          return send(res, 200, session);
        }
      }
      return send(res, 400, {
        code: 'invalid_credentials',
        message: 'Synthetic fixture denial',
      });
    }
    if (
      ['/auth/v1/signup', '/auth/v1/recover'].includes(u.pathname) &&
      req.method === 'POST'
    ) {
      const input = await body(req);
      if (
        typeof input.code_challenge !== 'string' ||
        input.code_challenge_method !== 's256' ||
        u.searchParams.get('redirect_to') !== callback
      ) {
        return send(res, 400, {
          code: 'validation_failed',
          message: 'Expected fixture PKCE challenge and callback',
        });
      }
      const recovery = u.pathname.endsWith('/recover');
      messages.set(
        recovery ? 'recovery-fixture-code' : 'verify-fixture-code',
        input.code_challenge,
      );
      return send(
        res,
        200,
        recovery ? {} : { ...user, email_confirmed_at: undefined },
      );
    }
    if (u.pathname === '/auth/v1/user' && authorized) {
      if (req.method === 'PUT') {
        const input = await body(req);
        if (typeof input.password !== 'string' || input.password.length < 12)
          return send(res, 400, { code: 'weak_password' });
        password = input.password;
      }
      return send(res, 200, user);
    }
    if (u.pathname === '/auth/v1/logout' && authorized) return send(res, 204);
    if (u.pathname.startsWith('/api/v1/auth/') && !authorized)
      return send(res, 401, { code: 'authentication_required' });
    if (
      u.pathname === '/api/v1/auth/me' ||
      u.pathname === '/api/v1/auth/profile/sync'
    ) {
      return send(res, 200, {
        data: {
          id: subject,
          display_name: 'Fixture account',
          platform_capabilities: [],
        },
      });
    }
    if (u.pathname === '/api/v1/auth/memberships')
      return send(res, 200, { data: businesses });
    if (u.pathname.startsWith('/api/v1/auth/memberships/')) {
      const entry = businesses.find((b) =>
        u.pathname.endsWith('/' + b.business_id),
      );
      return entry
        ? send(res, 200, { data: entry })
        : send(res, 403, { code: 'access_denied' });
    }
    return send(res, 404, { code: 'not_found' });
  } catch {
    return send(res, 400, { code: 'invalid_fixture_request' });
  }
}).listen(port, '127.0.0.1', () => {
  console.log('Browser QA fixture listening on loopback port ' + port);
});
