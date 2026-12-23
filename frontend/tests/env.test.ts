import { parseEnvironment } from '@/lib/env';

describe('public environment validation', () => {
  it('provides a nonsecret local development default', () => {
    expect(parseEnvironment({}, true)).toEqual({
      apiBaseUrl: 'http://localhost:8080/api/v1',
      development: true,
    });
  });
  it('accepts explicit HTTPS production configuration', () => {
    expect(
      parseEnvironment(
        {
          VITE_API_BASE_URL: 'https://api.example.invalid/api/v1/',
          VITE_SUPABASE_URL: 'https://example.supabase.co',
          VITE_SUPABASE_PUBLISHABLE_KEY: 'sb_publishable_offline_example',
        },
        false,
      ).apiBaseUrl,
    ).toBe('https://api.example.invalid/api/v1');
  });
  it.each([
    undefined,
    '',
    'no-url',
    'http://api.example.invalid',
    'ftp://api.example.invalid',
    'https://user:placeholder@api.example.invalid',
    'https://api.example.invalid?q=1',
    'https://api.example.invalid#fragment',
  ])(
    'rejects unsafe production config (%s) without echoing values',
    (value) => {
      expect(() =>
        parseEnvironment({ VITE_API_BASE_URL: value }, false),
      ).toThrow(/VITE_API_BASE_URL/);
    },
  );
  it('rejects unapproved VITE variables to catch accidental private config', () => {
    expect(() =>
      parseEnvironment({ VITE_PRIVATE_KEY: 'placeholder' }, true),
    ).toThrow('Public environment configuration is invalid');
  });
  it('requires production Auth and rejects private keys and unapproved provider origins', () => {
    const config = { VITE_API_BASE_URL: 'https://api.example.invalid/api/v1' };
    expect(() => parseEnvironment(config, false)).toThrow(/SUPABASE/);
    expect(() =>
      parseEnvironment(
        {
          ...config,
          VITE_SUPABASE_URL: 'https://example.supabase.co',
          VITE_SUPABASE_PUBLISHABLE_KEY: 'sb_secret_fixture_only',
        },
        false,
      ),
    ).toThrow(/SUPABASE/);
    expect(() =>
      parseEnvironment(
        {
          ...config,
          VITE_SUPABASE_URL: 'https://supabase.co.example.invalid',
          VITE_SUPABASE_PUBLISHABLE_KEY: 'sb_publishable_offline_example',
        },
        false,
      ),
    ).toThrow(/approved/);
  });
});
