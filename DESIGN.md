# ReserveNa design system

## Scope and visual authority

Commit 02 implements one branded welcome surface and its error/not-found states, not the marketplace homepage. Follow [UI.md](UI.md). The generated desktop/mobile concept uses open space, a large two-line promise and a quiet development status rail. The product facts and palette are supplied by the Commit 02 brief; the concept is an implementation reference, not a claim of user approval.

Focused UI/UX research suggested hospitality typography and generous separation. Its generic funnel, red palette and multiple CTA recommendations were rejected because this brief specifies emerald branding and prohibits fake/nonfunctional product actions. The chosen surface is an introduction, with a real development-only connectivity check.

## Tokens

| Role | Value |
| --- | --- |
| Brand emerald | #059669; wordmark accent and non-text accents |
| Dark forest | #064E3B; display type, primary controls and accessible foreground on light surfaces |
| Amber accent | #F59E0B; small underline, never small text on white |
| Background | #F8FAFC; exact cool light surface |
| Text | #0F172A |
| Muted text | #475569 |
| Border | #CBD5E1 |
| Error text | #991B1B |
| Focus | #064E3B, 3px with 3px offset |
| Spacing | 4, 8, 12, 16, 24, 32, 48, 64, 96px |
| Radius | 6px controls; no page cards |
| Elevation | None on the welcome page; reserve 0 4px 16px rgb(15 23 42 / 8%) for future overlays |
| Type | Self-hosted Manrope variable; sans-serif fallback; 400/500/600/700/800 |
| Display | 52–96px, 1.04 line-height, -0.04em tracking maximum |
| Body | 18–24px, 1.5 line-height; description max 43ch |
| Chrome | 14px/1.5; wordmark 28–36px |
| Breakpoints | 640, 768, 1024, 1280, 1536px (Tailwind defaults); fluid layout between them |

## Composition and components

Full-height open layout, 6px top emerald rule, max-width 1312px and fluid 24–64px gutters. Wordmark at top, generous gap to left-aligned heading “Book local.” / “Book easy.”, short amber underline, Bisaya line, product description. The right side remains quiet. No artwork, stock content, counters or fake booking actions. Bottom status rail appears only in Vite development builds; footer reads “Made for local connections.” and “Cebu, Philippines”. Small screens retain reading order and stack the status/footer without clipping. Short-height screens may scroll naturally.

Use shadcn Button for genuine actions; native semantics for layout and status text, with decorative Lucide RefreshCw hidden from assistive technology. No container cards or decorative icons. Pending check: “Checking backend…”; verified success: “Backend connected”; network failure: “Backend unavailable”; timeout and invalid-response errors are explicit. “Check again” performs one actual request and is disabled while it is pending. Error boundary and not-found pages provide a working return-home link.

## Authentication and account

The authentication pages reuse the welcome page's type, forest, emerald and amber. On desktop, a short brand headline anchors the left column while the form occupies a readable measure on the right. Below 768px the form stands alone under the shared header. Forms use explicit labels, field-level validation, a 44px password visibility control and a full-width submit button. Recovery, verification and account errors explain the next available action. Keep the account page open and list actual memberships with scoped access details. The header shows Sign in or Account only when this deployment configures Auth.

## Interaction and accessibility

No decorative motion. Control color transitions last 150ms and respect reduced motion. Keyboard focus is visible; controls have >=44px touch targets. Status is a polite live region and always includes text rather than color alone. Skip link targets the main region. Large headline contrast uses forest; emerald/amber are not used for small low-contrast text. Production does not load or render the development health panel. Check all widths required in AGENTS.md, keyboard focus, reduced motion, console/network behavior and production output.
