# Frontend (planned)

No application scaffold exists in Commit 01. The planned stack is React/Vite with strict TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, React Hook Form, Zod, Vitest, and Playwright. Follow the [architecture](../docs/architecture.md) and [roadmap](../docs/roadmap.md).

Before UI implementation, research the product audience and create a project-specific DESIGN.md under the applicable design workflow. Public and business interfaces must support guest booking, accessible states, and responsive layouts. Only public Supabase configuration belongs in browser builds. All protected business operations go through Go.
