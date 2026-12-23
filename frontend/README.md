# ReserveNa frontend

ReserveNa uses React, Vite, TanStack Query and a centralized API client. Commit 05 adds Supabase Auth using the official JavaScript SDK 2.121.0 and React Hook Form/Zod. The account, verification and recovery routes and local test commands are documented in [authentication](../docs/authentication.md).

Use Node 24.x >=24.13.0 and npm 11.x. From this directory: `npm ci`, then `npm run dev`; open http://localhost:5173. The default API is http://localhost:8080/api/v1. For an override, set VITE_API_BASE_URL before startup, or copy [.env.example](.env.example) to an ignored .env.local. VITE-prefixed values are public and embedded in browser builds. Configuration validation rejects unapproved VITE keys, URLs with credentials/query/fragment, and HTTP production URLs without echoing raw values.

Verification uses `npm run format:check`, `npm run lint`, `npm run typecheck` and `npm run test:run`. Set an approved HTTPS API origin, Supabase URL and publishable key for `npm run build`. Use the synthetic build settings in [CI](../.github/workflows/ci.yml) for offline verification. Static hosting must route app paths to index.html and preserve distinct API paths. Production omits the development health panel.

Vitest/React Testing Library tests use deterministic network mocks. The API client validates schemas and binds bearer requests to the configured origin. It omits cookies and refuses redirects for authenticated requests. Query retries are disabled and account queries are scoped by subject and tenant. Providers create isolated QueryClients per app/test mount.

Path alias @ maps to src in TypeScript, Vite, Vitest and shadcn config. The official shadcn Radix Button is source-controlled and adapted for a 44px small-button target. Styling follows [DESIGN.md](../DESIGN.md) and [UI.md](../UI.md); Manrope's Latin font is served locally from its locked Fontsource package. Tailwind v4 uses the Vite plugin and CSS theme variables, not a legacy config file. Strict TypeScript also enables checked indexing and exact optional property types.

TypeScript 6.0.3 is intentionally used because the selected typescript-eslint supports <6.1. Package versions were verified against npm and compatible peer requirements; installed direct versions follow (package-lock.json pins the complete graph). The shadcn generator used was 4.24.1; it is not a production dependency.

| Package                      | Version | Scope           |
| ---------------------------- | ------- | --------------- |
| @fontsource-variable/manrope | 5.3.2   | dependencies    |
| @hookform/resolvers          | 7.0.13  | dependencies    |
| @supabase/supabase-js        | 2.121.0 | dependencies    |
| @tanstack/react-query        | 5.108.7 | dependencies    |
| class-variance-authority     | 0.7.1   | dependencies    |
| clsx                         | 2.1.1   | dependencies    |
| lucide-react                 | 1.89.0  | dependencies    |
| radix-ui                     | 1.8.4   | dependencies    |
| react                        | 19.3.1  | dependencies    |
| react-dom                    | 19.3.1  | dependencies    |
| react-hook-form              | 7.93.0  | dependencies    |
| react-router                 | 8.5.4   | dependencies    |
| tailwind-merge               | 3.7.3   | dependencies    |
| zod                          | 4.6.7   | dependencies    |
| @eslint/js                   | 10.0.1  | devDependencies |
| @tailwindcss/vite            | 4.3.5   | devDependencies |
| @testing-library/jest-dom    | 8.0.0   | devDependencies |
| @testing-library/react       | 16.3.3  | devDependencies |
| @testing-library/user-event  | 14.6.14 | devDependencies |
| @types/node                  | 24.19.4 | devDependencies |
| @types/react                 | 19.3.3  | devDependencies |
| @types/react-dom             | 19.3.0  | devDependencies |
| @vitejs/plugin-react         | 6.3.1   | devDependencies |
| eslint                       | 10.16.0 | devDependencies |
| eslint-plugin-react-hooks    | 7.1.1   | devDependencies |
| eslint-plugin-react-refresh  | 0.5.8   | devDependencies |
| globals                      | 17.15.0 | devDependencies |
| jsdom                        | 29.1.1  | devDependencies |
| prettier                     | 3.10.2  | devDependencies |
| tailwindcss                  | 4.3.5   | devDependencies |
| typescript                   | 6.0.3   | devDependencies |
| typescript-eslint            | 8.75.0  | devDependencies |
| vite                         | 8.4.2   | devDependencies |
| vitest                       | 5.1.2   | devDependencies |
