# Frontend Architecture

The frontend is a feature-oriented React + TypeScript application. Extend the existing Vite app; do not create a parallel app or move files in a way that breaks the current login/session flow.

## Target source layout

```text
frontend/src/
├── app/
│   ├── App.tsx                 # Application composition (migrate from src/App.tsx)
│   ├── providers.tsx           # Query and theme providers
│   ├── ErrorBoundary.tsx       # Application-level rendering recovery
│   └── router/                 # Route definitions, guards and lazy boundaries
├── features/
│   ├── auth/                   # Login, MFA, session bootstrap and password flows
│   ├── theme/                  # Theme preference and theme behavior
│   ├── platform-admin/
│   │   ├── api/                # Platform Admin API functions
│   │   ├── queries/            # TanStack Query hooks and keys
│   │   ├── components/         # Feature-only components
│   │   └── pages/              # Platform Admin routes/pages
│   ├── school-admin/
│   │   ├── api.ts              # School Admin API functions
│   │   ├── queries.ts          # TanStack Query hooks and query keys
│   │   ├── components/
│   │   └── pages/
│   └── dashboard/              # Shared role-aware overview widgets
├── shared/
│   ├── api/                    # Shared API utilities and typed contracts
│   ├── components/             # Design-system primitives and feedback states
│   ├── hooks/                  # Reusable UI hooks
│   ├── layouts/                # Shared authenticated and public shells
│   ├── types/
│   └── utils/
├── lib/
│   └── api.ts                  # Existing authentication-aware HTTP client (migrate carefully)
├── styles/
│   ├── tokens.css              # Semantic design tokens
│   └── theme-overrides.css     # Theme-specific presentation
├── App.tsx                     # Transitional entry; migrate after routes are verified
├── main.tsx
└── styles.css                  # Base layout and shared component styles; colors use semantic tokens
```

## State ownership

- **TanStack Query:** API/server state, caching, request cancellation, invalidation and retry policy.
- **Zustand:** small cross-page client preferences such as appearance mode, visual theme style, and accent palette. Do not mirror API data into Zustand.
- **React state:** local transient UI state (open dialog, active tab, input text).
- **React Hook Form + Zod:** introduce when building substantial validated forms; do not add them to simple read-only screens.

## Implementation rules

- Keep feature API functions separate from React components.
- Keep query keys centralized within their feature and invalidate the narrowest affected keys after mutations.
- Keep authorization on the API. Client permissions only control presentation/navigation.
- Lazy-load route pages, not tiny shared primitives. Keep login, session bootstrap and the authenticated shell responsive.
- Use shared semantic design tokens for colors, typography, spacing, radii, shadows and control sizing. Appearance mode (Light/Dark/System/Schedule), visual theme style, and accent palette are three independent preferences. Appearance owns neutral surfaces and text; theme style owns effects and surface treatments; accent palette owns brand and interactive accents only. `styles/tokens.css` is the only source of literal color values; component styles must use semantic CSS variables and must not introduce hex, RGB/HSL or named color literals. Run `npm run check:styles` and verify every shared component in all supported combinations. Persist preferences. Use shared loading/error/empty components; do not duplicate one-off page styling.
- Every feature should define loading, empty, error, success and permission-denied behavior.
- Clear user-scoped query cache on logout/account changes.
- Do not add a dependency without a concrete need and bundle-size consideration.

## Authentication and navigation invariants

- Keep session bootstrap separate from route rendering. The app must remain in a neutral loading state until the server has validated any existing session.
- Implement public-only routes (such as sign-in) and protected routes with explicit guards. An authenticated user visiting a public-only sign-in route is redirected to their authorized landing page; an unauthenticated user visiting a protected route is redirected to sign-in.
- Route guards are a user-experience mechanism only. Backend middleware and permission checks remain the security boundary.
- Centralize access-token renewal, refresh-session rotation, retry limits and concurrent refresh coordination in the API client. Never implement independent refresh logic in individual pages.
- On terminal authentication failure, clear tokens, query cache and all user-scoped client state together. On identity change, do the same before rendering the new account.
- Preserve an authorized deep-link destination across login, MFA and mandatory password-change gates. Re-check authorization before returning to it.
- Do not persist passwords, OTPs, MFA secrets or recovery codes. Keep authentication challenges short-lived and handle them only through the backend contract.

## Shared interaction conventions

- All mutations use a consistent pending/disabled state, prevent duplicate submission and provide accessible success/error feedback.
- Forms preserve safe values after recoverable errors, validate inline, support autofill/password managers and include accessible show/hide controls for password fields.
- Destructive actions require explicit confirmation with a clear explanation. Unsaved changes must not be silently lost.
- Every page implements loading, empty, error, offline/retry, permission-denied and success states using shared components.
- Common navigation, page headers, form controls, alerts, dialogs and responsive patterns must be shared rather than recreated per role.
- User-facing copy is concise, action-oriented and non-technical. Avoid unnecessary screens, repeated prompts and redundant confirmation steps.
## Current migration status

The current frontend already contains working sign-in/MFA/session handling and an initial dashboard. The foundation is being introduced incrementally: QueryClient and Zustand appearance, visual theme style, and accent preferences are wired independently at the root; centralized semantic tokens, eight accent palettes, six visual theme styles, Light/Dark/System/Schedule controls, token-based shared styles, a CSS token guard, dashboard skeleton and error boundary have been added. Platform Admin management and school onboarding are implemented against the currently registered backend endpoints, with the Platform Admin page code-split. School staff data is the first School Admin query migrated to TanStack Query. Shared component colors have been migrated to semantic tokens and are guarded by `npm run check:styles`; remaining legacy layout dimensions should be migrated in small verified steps rather than rewritten all at once.
## Field labels, requiredness and contextual help

- Every editable field must visibly identify itself as **Required** or **Optional**. Use an explicit text marker; an asterisk can be supplementary but cannot be the sole signal. For conditional fields, state the condition in plain language.
- Use a shared field-label/help primitive rather than one-off tooltip markup. Add an information icon when a field's purpose, accepted format, allowed values, range/length, privacy implications or dependency is not self-evident.
- Help must work on pointer hover and keyboard focus/click, remain available to touch users, have an accessible name/description, and not rely on hover alone.
- Keep examples and constraints close to the field. Place validation errors directly beneath the affected field and connect them with aria-describedby/aria-invalid. A placeholder is never the only label or instruction.
- Keep UI requiredness consistent with frontend validation, API/service rules and database constraints. Conditional requirements must be represented explicitly rather than silently enforced only by the backend.
- When a prerequisite query fails, show the cause and a retry action. Do not leave an apparently editable form with a permanently disabled Save button; disable unsafe edits until existing values are loaded, and never let a failed read result in accidental blank-overwrite behavior.
