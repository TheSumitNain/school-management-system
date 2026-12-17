# Frontend Documentation

<badge>Implementation in progress</badge>

The web stack is React + TypeScript + Vite.

The mandatory cross-project usability contract is documented in [Product UX and Usability Standards](../product/UX-STANDARDS.md). Every frontend change must comply with it.

## Phase 1 users and delivery priority

The first frontend delivery must complete both administrator workspaces:

1. **Platform Admin workspace** — global platform operations, school onboarding, Platform Admin lifecycle, permission delegation and read-only platform audit history protected by `platform.audit.read`.
2. **School Admin workspace** — school operations, staff, roles and permissions, academic setup (including optional section medium), students, attendance, timetable and guardians, subject to available backend APIs and authorization.

The current timetable page also supports the Teacher read-only workflow using the current academic year and the teacher's own scheduled entries. Build and verify school operations in the dependency order documented in [Phase 1 School Operations — Task-by-Task Build Order](../product/PHASE1-WORKFLOW-ORDER.md): academic foundations → subjects → teacher/staff accounts → teacher assignments → student admission/enrollment → timetable → attendance → examinations/results → notices/dashboard integration. Reuse existing pages and APIs; do not duplicate Subject Management or rebuild the existing timetable. Parent OTP login, OTP/SMS delivery, parent dashboards and Parent/Driver mobile interfaces are Phase 2 and remain deferred.

## Staff Management

The School Admin Staff Management page maintains employee details separately from login credentials. Employee full name, employee code, designation and one mobile number are required; email and joining date are optional. Employee codes are unique within a school. Employment status is Active/Inactive and is distinct from login-account status. Creating a staff member creates the employee profile and login account in one backend transaction. Inactive employment disables login access; reactivating employment does not automatically enable a disabled account. Existing staff accounts without profile data remain visible as incomplete and must be completed by an administrator.

## Frontend UI and styling requirements

These requirements apply to every frontend page and shared component:

- **Responsive by default:** layouts must work on mobile phones, tablets, laptops and wide desktop screens. Navigation, tables, forms, dialogs and dashboards must adapt to smaller viewports without horizontal overflow or unusable controls.
- **Separate CSS files:** keep styling in dedicated CSS files (or CSS modules where the project convention supports them). Do not put large page/component styles inline or mix styling concerns into application logic. Reuse shared styles and design tokens.
- **One centralized design system:** login, MFA, onboarding, dashboards, settings, tables, dialogs and every other page must use the same shared design tokens and reusable components. No page may invent its own unrelated visual style.
- **Centralized visual tokens:** `src/styles/tokens.css` is the single source of truth for semantic colors and shared design primitives. Component styles must consume CSS variables; do not add literal hex, RGB/HSL or named colors outside this file. Run `npm run check:styles` to prevent hard-coded colors from returning. Also define and consistently use tokens for typography/font family, font sizes, font weights, line heights, spacing, sizing, radii, control heights, breakpoints and layering/z-index in every new or substantially updated component. Migrate existing layout dimensions to shared scales incrementally and verify each change.
- **Consistent sizing and typography:** establish a documented type scale and spacing scale. Buttons, inputs, labels, headings, cards, tables and alerts must have consistent sizing and alignment across routes.
- **Independent theme system:** support Light, Dark, System and Automatic Schedule appearance modes; six visual theme styles (Glassmorphism, Linear Gradient, Minimal Professional, Soft Depth, Elegant Executive and Midnight Glow); and eight independent accent palettes (Royal Blue, Ocean Teal, Slate, Forest, Amethyst, Mauve, Champagne Gold and Soft Rose). Appearance owns neutral surfaces and text, theme style owns visual effects and surface treatments, and accent palettes own brand/interactive accents only. Persist all three preferences independently and respect operating-system preference when System is selected. Preserve readability, accessibility, responsive layouts, and semantic status colours in every supported combination.
- **Consistent shared components:** use reusable buttons, inputs, selects, tables, cards, badges, dialogs, dropdowns, page headers, breadcrumbs, alerts, tooltips and navigation components. Prefer composition over duplicating page-specific implementations.
- **Global action notifications:** the application-level ToastViewport is the shared destination for successful user actions on every page. Trigger it from each mutation/action success handler; do not rely on modal-local or page-local feedback as the only success notification. Use concise, action-specific messages, keep field validation beside the affected field, and retain inline feedback for validation and actionable errors. Toasts must remain visible above dialogs, support keyboard dismissal/focus, pause while hovered or focused, and remain responsive on narrow screens.
- **Consistent app shells:** use shared layout and components with permission-aware navigation and role-specific routes; do not create duplicated role-specific shells.
- **Polished alignment and interaction:** maintain consistent grids, spacing, alignment, responsive behavior, transitions and interaction feedback. Avoid layout shifts, clipped content, overlapping elements, flicker and inconsistent page-to-page behavior.
- **Accessibility:** provide keyboard navigation, visible focus indicators, sufficient contrast in every theme, semantic controls and labels, and reduced-motion support. Do not communicate status by color alone.

### Application frame surfaces (mandatory)
- Accent palette selection must never recolour neutral workspace, header, sidebar, card, form, modal, or table surfaces. Appearance mode owns those surfaces; theme style owns their visual treatment.


- Treat the authenticated dashboard as three visibly themed regions: navigation sidebar, top header, and the full workspace canvas. Light/Dark/System must update all three immediately.
- The top header uses the dedicated topbar surface token; the workspace canvas behind and around page content uses the workspace background token. Cards and form panels use raised surface tokens, retaining clear but restrained contrast against the canvas.
- Apply the frame backgrounds at the shared application-shell level, not as page-specific fixes. Verify that short pages, long pages, scrolling, and mobile layouts do not expose a stale light-colored strip or canvas.

### Full-workspace theme coverage (mandatory)

- Light/Dark/System appearance applies to the entire authenticated workspace, not only the sidebar or navigation. The shell and main content column must use the semantic page-background and text tokens so the full area behind page content visibly changes with the selected appearance.
- Keep the top bar, cards, panels, tables, form controls, dialogs, overlays, menus, tooltips, loading states and empty/error states on their appropriate semantic surface tokens. Do not hard-code a light background on a page container.
- Switching appearance must update the workspace immediately without navigation or a page reload. Verify both desktop and mobile layouts, including the area around the centered page content and below short pages.

## Cross-browser and cross-device UI consistency (mandatory)

The application must present one coherent, theme-matched interface across supported browsers and devices, including Chrome, Edge, Firefox, Safari and Apple platforms. Treat browser/OS defaults as implementation differences to manage, not as the product design.

- **Normalize native controls centrally:** define shared CSS for select, option/optgroup, date/time inputs, checkbox, radio, range, buttons, text inputs, textarea, placeholder, focus, autofill, text selection and scrollbars. Use semantic theme tokens for surfaces, text, borders, accent/checked states and focus indicators. Do not rely on browser-default blue selection, focus or accent colors.
- **Avoid per-page browser fixes:** shared control normalization belongs in the global theme layer. Page CSS may set layout and dimensions, but must not reintroduce platform-default control colors or inconsistent control chrome.
- **Select menus:** use the shared `src/shared/components/Select.tsx` component when app-owned popup styling is required. It owns option hover/selected colors and keyboard navigation; do not build one-off dropdowns inside feature pages. Apply it progressively to every user-facing native select, preserving each field's labels, disabled state and value semantics.
- **Date pickers:** use the shared `src/shared/components/DatePicker.tsx` for every user-editable date field; do not introduce page-specific calendars or native `input type="date"` controls. Users must be able to switch directly between day, month and year views, navigate year ranges by decade, and select older dates without stepping through every month. After selection, the field must immediately display the selected date in the consistent `DD MMM YYYY` format; edit forms must display the saved date, and clearing a date must visibly restore its placeholder. Preserve labels, inline validation, keyboard/touch access, theme-matched navigation, selected/today states and min/max constraints. Keep date-only values in `YYYY-MM-DD` form using the authenticated school's configured IANA timezone (not the viewer device's local date); avoid UTC instant conversion that can shift the selected day. If the school timezone is unresolved, do not silently fall back to IST or browser time for a current-date default or Today action. Use `src/shared/date/schoolDate.ts` timezone-aware helpers for today's date and year-relative bounds. Audit every new or modified page for date fields before considering it complete.
- **Native popup limitations:** style the input field and supported calendar indicator, but do not assume CSS can theme native select or calendar popups consistently. App-owned controls are the route to consistent popup appearance; do not add a one-off custom popup per page.
- **Custom controls must preserve behavior:** do not remove native semantics, keyboard support, labels, validation, form submission, autofill or accessibility merely to make controls look alike. Prefer native controls when their visual differences are acceptable; use custom components only where cross-platform visual parity is necessary.
- **Browser rendering limits:** identical pixel rendering cannot be guaranteed across different OS font rasterizers, system fonts, device pixel ratios and browser engines. Use bundled/consistent typography where licensing permits, explicit sizing/line-height, CSS normalization and responsive acceptance tests to keep the experience materially consistent.
- **Test real engines and devices:** verify Chromium, Firefox and WebKit/Safari, including iOS/iPadOS Safari and macOS Safari where supported. Check light/dark themes, keyboard and touch interaction, zoom, reduced motion, forced-colors/high-contrast mode, autofill, native popup behavior and narrow viewports. Record unavoidable native UI differences and replace them with app-owned components only when needed.

Acceptance criterion: no unintentional browser-default colors or control styling may leak into the product UI. Any remaining native popup difference must be documented and explicitly accepted, or replaced by a shared accessible custom component.

## Performance, loading and reliability requirements

The application must feel fast and remain lightweight. Performance is a product requirement, not a later optimization:

- **Keep the initial bundle small:** avoid unnecessary dependencies and heavy UI libraries. Prefer native platform capabilities and small, focused packages. Review the bundle impact before adding a dependency.
- **Route-level code splitting:** lazy-load substantial route/page modules where it reduces initial JavaScript. Keep the login and first authenticated shell responsive; do not introduce lazy-loading waterfalls or delay critical interactions.
- **Intentional prefetching:** prefetch likely next routes or data when it is useful and safe (for example, on navigation intent or idle time), without downloading every admin module at startup.
- **Efficient API state:** use TanStack Query for server/API state with deliberate query keys, caching, stale times, cancellation, invalidation and retry policies. Do not refetch needlessly or retry non-retryable mutations blindly. Keep client-only UI state separate (for example, in Zustand or React state).
- **Fast rendering:** paginate or virtualize genuinely large lists when appropriate, avoid unnecessary rerenders, keep components appropriately scoped, and debounce expensive search/filter requests. Do not add virtualization where normal lists are small.
- **Loading feedback:** every asynchronous page and action must provide an intentional loading state. Use theme-aware skeletons for content layouts, lightweight spinners for short actions, and disabled/progress states for submitted buttons. Avoid blank screens and avoid showing skeletons for longer than necessary.
- **Complete UI states:** design and implement loading, skeleton, empty, error, success, validation, offline/network and permission-denied states consistently. Provide retry/recovery actions where appropriate and do not expose raw stack traces or sensitive server details.
- **Prevent layout shift:** skeletons should approximate the final content dimensions. Reserve space for images, charts and asynchronously loaded sections.
- **Resilient failure handling:** use an application-level error boundary and appropriate route/component boundaries so one rendering failure does not unnecessarily take down the entire application. Handle failed API requests, expired sessions and network interruptions gracefully. Log actionable diagnostics without secrets or personal data.
- **Safe request lifecycle:** cancel obsolete requests where possible, prevent stale responses from overwriting newer state, and avoid duplicate submissions. Handle refresh/session expiry centrally and consistently.
- **Motion discipline:** keep transitions subtle and short, respect reduced-motion settings, and avoid animations that delay interaction or make the UI feel heavy.
- **Measure rather than guess:** check production build output and bundle sizes, test on realistic mobile/network conditions, and profile slow routes and interactions. Set and maintain sensible performance budgets as implementation matures.

Do not claim that crashes or delays can be made impossible. Instead, engineer for graceful degradation, clear recovery paths, automated checks and reliable behavior.

## Integration and security contract

- The backend is the source of truth for identity, permissions and resource access.
- `GET /auth/me` returns principal identity and, for Staff and Platform Admin, the current sorted effective permission keys.
- Permission keys may guide navigation visibility only. Every API operation must still be authorized server-side.
- The client must handle authentication expiry, logout, MFA challenges/enrollment and temporary-password restrictions.
- Do not trust school IDs, role labels, permission lists or selected student IDs supplied by the browser as authorization proof.
- Never put credentials, MFA secrets, recovery codes or access tokens in source control, logs or user-visible diagnostics.
- Clear user-specific cached server data on logout and account/session changes; do not persist sensitive API responses unnecessarily.

## Product-wide UX and session rules (mandatory)

These rules apply to every role and every screen. Treat them as acceptance criteria, not optional polish.

### Authentication, routing and session continuity
- A successfully authenticated user with a server-valid session must not be shown the login screen again just because they open or manually type the login URL. Redirect them to their permitted authenticated landing page.
- Apply the same behavior to Platform Admin, School Admin, Teacher and Parent when their respective login flows are in scope. Role differences must not create inconsistent session behavior.
- On initial load or browser refresh, show a lightweight branded loading/skeleton state while validating the existing session with the backend. Never flash the login page before session validation finishes.
- A token stored in the browser is not proof of authentication. Validate identity/session with the backend before rendering protected content.
- Handle access-token expiry centrally. If the supported refresh-session flow can renew the session, renew it once safely and replay eligible requests without asking the user to log in. Prevent concurrent requests and browser tabs from racing refresh-token rotation; coordinate rotation with the browser's cross-tab lock where supported.
- Use a same-origin persistent HttpOnly, SameSite=Lax refresh cookie (Secure in production). Keep short-lived access tokens in memory only; never persist refresh tokens in localStorage or sessionStorage. The refresh cookie is scoped to the browser-facing `/api/auth` path, uses a 400-day Max-Age and is renewed after each successful refresh. The server-side session has no absolute expiry; actual persistence remains subject to browser cookie-retention policies.
- On app startup, reload and validate the session through the backend before showing login. A new tab in the same browser profile must reuse a valid session without asking the user to sign in again.
- Broadcast logout, account changes and server-confirmed session expiry across tabs. A logout in any tab must revoke the server-side session family, expire the shared refresh cookie, clear user-scoped caches in every open tab and return every tab to login.
- Enforce one active account per browser profile, not one account per physical device. All tabs in the same browser profile share the same authenticated principal; a successful sign-in as another account replaces the active account in every tab. Each tab must clear the previous user's access token and cached data, then revalidate the shared HttpOnly refresh cookie with the backend before rendering the new account.
- Pin the authenticated principal identity (principal ID, principal type and school ID where applicable) in browser-profile storage after explicit sign-in, alongside the shared refresh cookie. Every refresh response must include a valid principal and match that pinned identity. If the marker is missing (legacy session) or differs, reject the refresh, clear user-scoped state and require explicit sign-in; never silently render a different account. A deliberate account-change notification from another tab preserves the newly published identity marker while each tab clears its old access token and revalidates the shared session. Publish the identity marker while still holding the cross-tab authentication lock.
- Account-change notifications must contain no credentials or tokens. Serialize login, MFA completion, refresh-token rotation and logout with the same cross-tab lock where supported, so an older refresh response cannot overwrite a newly established session. If cross-tab locking is unavailable, retain server-side refresh replay protections and fail safely.
- Different browser profiles and different devices maintain independent sessions; users may sign in on multiple devices.
- If the refresh session is expired, revoked, replay-invalidated or otherwise rejected, clear user-scoped state and send the user to login with a clear, non-technical message. Platform Admin and School Admin sessions do not expire due to inactivity; they remain valid until manual logout or a security/account event revokes them.
- Logout must revoke the server session, clear the shared cookie, in-memory access token and user-scoped caches, and return to login. Account switching must never show the previous user's cached data.
- Protected deep links must return the user to the originally requested page after successful login, only if that page is authorized. Otherwise route to a safe permitted page and explain access denial.
- Browser back/forward, reload and opening a protected URL in a new tab must preserve correct authentication and authorization behavior.
- Platform Admin and School Admin must complete MFA on every fresh login. Background access-token refresh and restoration of an existing valid session must not repeat MFA. MFA enrollment and temporary-password change remain authentication gates; do not bypass them through direct URLs or client-side state manipulation.
- Never log, display in diagnostics, or ask users to share passwords, access/refresh tokens, MFA secrets, OTPs or recovery codes.

### Low-friction interaction rules
- Do not make users repeat information already provided in the current workflow. Preserve safe, non-secret form values after validation or recoverable server errors; clear password fields when appropriate.
- Prevent accidental duplicate submissions. Disable the relevant submit action while a request is in progress and show a concise progress label.
- Every action must provide clear success or failure feedback in plain language. Keep feedback near the affected form or item; do not rely only on color or transient toast messages.
- Ask for confirmation before destructive or high-impact actions (deactivation, deletion, suspension, bulk changes). Explain the consequence before confirmation.
- Use sensible defaults and inline validation. Validate on blur/submit without interrupting typing; show exactly what needs correction.
- Password inputs must provide accessible show/hide controls. Use password managers and browser autofill correctly; never block paste or password managers.
- Make primary actions obvious, keep secondary actions visually quieter, and avoid unnecessary steps, repeated confirmations or modal chains.
- Provide search, filters, pagination and bulk actions only where they materially reduce work. Preserve filter/search state when navigating back where practical.
- Use plain, concise language. Avoid technical error codes and backend implementation details in normal user-facing messages. Provide a recovery action when possible.
- Destructive or irreversible actions must never be triggered by a single ambiguous click. Do not silently discard unsaved changes.
- Confirmation forms for destructive actions must open in the shared, centred Modal/ConfirmDialog layer rather than appearing at the bottom of a long page or list. Keep the selected record context, consequence, required reason and field-level validation inside the dialog; move focus into the dialog when it opens, prevent dismissal while the mutation is pending, and restore focus to the initiating action when it closes. Use a clearly styled secondary Cancel button and a visually distinct destructive confirmation button. Cancel must close the dialog without changing data.
- All controls must have labels, keyboard operation, visible focus, accessible names and touch-friendly targets. Respect reduced-motion preferences.
- Native checkbox and radio visuals are owned by the shared theme stylesheet. Checked-state selectors must retain enough CSS specificity to prevent page-level input rules from hiding the selected background or check mark. Any checkbox change must be tested for both its functional state and its visible checked indicator in the browser; do not accept a passing data/action assertion alone.
- Keep navigation and common actions consistent across roles; show only actions the current user can access, while the backend remains authoritative.
- Use semantic theme tokens for page/card accents (brand, info, success, warning, danger, violet, amber) rather than hard-coded palette colours. Accented surfaces must retain readable text, borders and controls in every supported palette and in Light/Dark/System modes; use a neutral surface underneath and subtle semantic borders/tints. Verify representative light and dark rendering when introducing a new accent.

### Self-explanatory workflows, dialogs and field-level validation (mandatory)

The product must guide a first-time school user through every task without requiring repeated help from the support team. These are shared acceptance criteria for every existing and future page; do not wait for a page-specific request to apply them.

- **Choose the right interaction:** use the shared `src/shared/components/Modal.tsx` for focused create, edit, update, reset and other multi-field tasks that would otherwise insert a form into a list or shift the page layout. The underlying page/list must remain in place. Use confirmation dialogs for destructive or security-sensitive actions and explain the consequence. Do not open a modal for simple search, filtering, navigation or a quick reversible toggle when inline interaction is clearer.
- **One shared dialog system:** do not build page-specific modal overlays. The shared modal must provide an accessible title/description, `role="dialog"`, `aria-modal`, keyboard focus management, Escape handling, focus restoration, background scroll locking, responsive sizing, theme support and a visible close/cancel path. Do not allow dismissal while a submitted action is still pending if that could create ambiguous outcomes.
- **Errors belong to their fields:** when multiple fields are invalid, show every relevant error together directly below its corresponding field. Never rely on one generic error box at the top or bottom as the only validation feedback. Associate each message with its input using `aria-describedby`, set `aria-invalid`, and use clear corrective wording (for example, “Enter a valid 10-digit phone number” rather than “Invalid value”).
- **Validate the complete form:** validate all applicable fields on submit and present all detected field errors in the same response. Use blur validation where it helps, but do not interrupt typing. Clear a field's error once that field becomes valid. Preserve non-secret values after client or recoverable server validation errors; clear password fields after security-sensitive failures/success where appropriate.
- **Server errors:** map structured server validation errors to the matching fields. If the server returns a general failure that cannot be tied to a field, show a concise form-level alert with a recovery step; do not mislabel it as a field error. A form-level summary may supplement field errors for accessibility, but must never replace them.
- **Labels and guidance:** every field needs a visible, specific label. Mark required fields consistently, provide examples or helper text for non-obvious formats, explain constraints before submission, and use sensible defaults. Do not make users guess what a field expects.
- **Task orientation:** dialog title, description and submit action must name the task and the selected record where relevant (for example, “Reset password for Rahul”). Explain consequential effects such as session revocation or a required password change before confirmation.
- **Consistent outcomes:** show progress on the action button, prevent duplicate submissions, keep errors near the affected field/form, confirm successful completion and explain the next logical step. Empty states must explain what is missing and how to get started; permission states must explain what access is needed and whom to contact where known.
- **No silent dead ends:** every recoverable failure should provide a next step such as correcting a field, retrying, changing a filter or contacting the appropriate administrator. Never expose stack traces, internal SQL, tokens or raw implementation details.
- **No unnecessary modal chains:** keep related steps together when practical, avoid asking for the same information twice, and never use a modal merely to display static information that belongs on the page.

A new or modified page is not complete until the developer has checked this standard against every action and form on that page. During review, record any intentional exception and its usability reason; “the page already worked” is not an exception.

### Universal page-state and quality checklist
Every page and asynchronous operation must deliberately handle: initial loading, background refresh, empty data, validation errors, API/server errors, network/offline failure, permission denied, success, pending mutation and session expiry. Never leave users at a blank screen or an unexplained spinner.

Before marking a workflow complete, verify:
- Desktop, tablet and mobile layouts; no clipped controls or accidental horizontal scrolling.
- Light, Dark and System theme behavior, including focus, hover, disabled, validation, error, success and skeleton states.
- Keyboard-only use, screen-reader labels and adequate contrast.
- Browser refresh, direct URL entry, back/forward navigation, account switching from another tab and session expiry/recovery.
- Slow network, failed request, retry and duplicate-click behavior.
- Production build, relevant automated tests and real backend API contract.
- No mock success states, fake data presented as real, or frontend-only authorization.

Do not ask the user for repeated screenshots or uploads when command output, logs, existing repository code or a concise description can establish the same fact. Request an image only when visual evidence is genuinely necessary.

## Work required before and during frontend implementation

1. Confirm the existing frontend source structure and preserve the current application rather than creating a parallel frontend.
2. Establish typed API client, environment configuration and secure session handling.
3. Establish shared design tokens, typography/spacing scales, theme provider, reusable components and app shell before building page-specific styling.
4. Establish server-state, client-state and form-state conventions; avoid overlapping state-management solutions.
5. Complete and verify the Platform Admin workspace.
6. Complete and verify the School Admin workspace.
7. Implement teacher/staff views with the backend's assignment and field-level limits.
8. Implement each workflow against documented API contracts with loading, skeleton, empty, validation, success and error states.
9. Verify responsive behavior at mobile, tablet and desktop widths, in every supported theme.
10. Verify production build, bundle size, route loading, browser workflows and graceful error recovery; ensure backend authorization remains effective when UI controls are bypassed.

## Section-wise Class Curriculum

The School Admin Class Curriculum editor follows Academic Year → Class → Section. Each section (including distinct streams such as Class 11 Art, Commerce and Science) has one current editable curriculum. Saving edits updates the same curriculum record; do not create a new version for ordinary subject/group changes. Changing the selected year or class clears dependent selections. The editor must keep the three subject types: Compulsory, standalone Optional and Optional Group. The curriculum API query key and request include the section ID; never cache or display curricula using only year and class. Student enrollment curriculum data is resolved by the student's assigned section in the backend. Before a subject is removed, show the exact affected-student count from the backend and require explicit confirmation. On confirmation, the backend atomically revokes affected active optional selections and soft-deactivates the curriculum subject while retaining selection history. Do not silently remove a student's choice.

## Frontend verification and Student Management browser acceptance

Run from `frontend`:

```cmd
npm run typecheck
npm run build
npm run test:e2e
```

- `npm run typecheck` runs the design-token guard and TypeScript project checks.
- `npm run build` runs the design-token guard, TypeScript build and Vite production bundle.
- `npm run test:e2e` runs the Playwright browser suite in Chromium.
- Student Management browser coverage includes admission, profile editing/reload, Parent Details, address/contact, medical/physical history, enrollment curriculum and subject choices, promotion, archive and inactive/archived read-only permissions.
- Background-refetch regression coverage must trigger an actual query refetch (for example, by focusing the browser after the configured stale window) and verify that unsaved drafts remain unchanged in Basic Details, Parent Details, Address, Contact, Medical and Physical forms.
- The app-wide QueryClient focus policy remains unchanged. Browser regression tests use the actual app QueryClient to invalidate active Student Management query families, then verify refetches do not overwrite unchanged drafts. Keep snapshot-based form synchronization intact.
- Latest fully verified frontend checkpoint `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26` passed the production build and all 11 Playwright tests in [run 43719842826](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842826). Coverage includes admission, profile editing, Parent Details, shared guardian profile propagation across two linked students while preserving each relationship's independent flags, full browser reload persistence, address/contact, medical/physical history, enrollment curriculum, promotion, archive/inactive permissions, background-refetch draft preservation, and cross-student draft/error isolation across Basic Details, Parent Details, Address, Contact, Medical and Physical sections. Backend CI for the same commit also passed the complete migration chain, PostgreSQL integration tests and `go vet ./...` in [run 43718944872](https://github.com/TheSumitNain/school-management-system/actions/runs/43718944872). These E2E tests use mocked API responses. They verify frontend behavior and API interaction contracts, but do not replace authenticated acceptance against the local API/database. Persistent local database migrations and writes remain subject to the approval and verified-backup safety gate documented in Project Status.

## Explicitly deferred

- Parent OTP login and OTP/SMS delivery.
- Parent dashboard and parent-facing web/mobile workflows.
- Driver mobile experience.

Do not create frontend routes, forms, mock authentication or placeholder flows for these deferred features as part of the current Phase 1 scope.


### Appearance controls

- Keep the authenticated header appearance control compact: it only switches between Light and Dark mode. Do not place palette selection or a multi-option appearance menu in the header.
- Put detailed appearance preferences in the authenticated Settings page: Appearance mode, visual theme style, and accent palette as three independent selectors. Existing saved palette IDs must safely migrate to supported accent values without resetting appearance or schedule preferences.
- Appearance preferences also support an optional Automatic schedule. Users choose local device times for Dark Mode and Light Mode; settings persist in the existing `schooldesk.theme` store, and the active theme updates while the app remains open. The compact header toggle remains a direct manual Light/Dark control; using it switches the preference to that explicit mode.
- Reuse the existing persisted Zustand theme store (`schooldesk.theme`). Moving controls must not reset saved mode or palette preferences.
- Keep the compact Light/Dark toggle accessible by keyboard and provide a clear accessible name describing the mode it will switch to.


The optional curriculum subject-selection boundary test was first added in `743970d82dc655e7c63d5a72c1097531ba2cb2dc`; its initial browser run exposed an incorrect expected group label, which was corrected. The UI copy was then improved for fixed-size groups and the final matching test passed in Frontend CI run [43719842826](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842826) and Backend CI run [43719842838](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842838), both on code commit `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26).


The final optional subject-selection boundary test commit `2b7e6c38f34f1ba28ca38dd3f3e527392b77fd26` passed Frontend CI [run 43719842826](https://github.com/TheSumitNain/school-management-system/actions/runs/43719842826): Vite production build and all 11 Playwright tests passed, including minimum/maximum selection boundaries and the exact-one-subject validation message. The subsequent backend-only tenant-isolation and route-permission tests passed Backend CI [run 43722175627](https://github.com/TheSumitNain/school-management-system/actions/runs/43722175627) on commit `0dbc82e4b4962d6f7d4158674d56b719198a75e6`: complete migration chain, PostgreSQL integration suite and `go vet ./...`, including cross-school student/profile/enrollment/location boundaries. Frontend source was unchanged by those backend-only commits.


## Dashboard-wide page and control styling

- Use one compact page-heading pattern across authenticated dashboard pages. Do not repeat the eyebrow/category label or a second descriptive sentence directly under the page title when the navigation and page title already establish context.
- Keep page titles aligned consistently and avoid decorative sub-header/divider rows that reduce the usable workspace. Preserve meaningful tabs, section boundaries, table headers, and accessibility landmarks.
- Search controls across modules must share the same height, border, radius, typography, icon spacing, and focus behavior. Keep search widths content-appropriate instead of stretching them across unused space.
- Search focus must not create a thick outline around both the input and its wrapper. Use a restrained, consistent focus treatment that remains clearly visible and keyboard accessible.
- Filter controls must use compact, purpose-sized widths; do not let a short option such as “All statuses” expand to fill a full toolbar row.
- Field labels with Required/Optional status and help icons use a consistent two-line arrangement: field name on the first line, status and help affordance together on the second line. Apply the same pattern in directory filters and forms.
- When a page needs multiple toolbar rows, align related controls deliberately and preserve a predictable responsive order. Student Directory uses Search + Academic Year on row one and Status + Refresh on row two; keep Enrollments toolbar behavior independent.
- Prefer shared global styles and reusable controls over page-specific visual overrides. Any module-specific layout should change only arrangement, not the shared control appearance.


### Shared layout refinements

- Keep the top and bottom spacing of page headers consistent across dashboard modules; page-specific styles must not introduce arbitrary heading margins.
- Student directory row action icon buttons use the same compact bordered geometry and interaction treatment as Staff list action buttons.
- Search inputs must not show a second nested browser border/rectangle on focus. Keep a single consistent wrapper control and an accessible keyboard focus treatment.
- Place Student Directory Refresh at the far right of its second toolbar row, aligned with the compact status filter row.

### Minimal authenticated dashboard header

- Do not repeat the current page name in a `Workspace / Page` breadcrumb when the page itself already displays its title. Keep one clear page title in the page content.
- Do not show decorative session-status text such as “Secure session” in the authenticated header. Security is enforced by the authentication system and does not need a redundant status label in the workspace UI.
- Keep the authenticated header limited to useful global controls (currently the theme toggle and Sign out), plus the mobile navigation control. Apply this shared rule to every authenticated dashboard page and role.

- The authenticated app shell uses a single page heading inside the page content; do not repeat the current page name in a `Workspace / Page` breadcrumb. Keep the top bar free of decorative session-status text such as “Secure session”.
- Keep the Light/Dark theme toggle and the single Sign out action together at the far right of the top bar on every authenticated page. Do not place a duplicate Sign out action in the sidebar.


- Roles & Permissions must use the shared page-heading vertical rhythm; do not combine a page-specific heading margin with the page grid gap.
- Settings must use the same outer content width and left/right gutters as other dashboard pages. Section spacing should be controlled by one layout gap, not stacked section margins.

- Roles & Permissions page must not introduce extra top padding; its page title must start at the same vertical position as other authenticated dashboard page titles.

- Authenticated page navigation uses browser-history URLs so refresh, direct links, and Back/Forward preserve the current module. Keep the page state synchronized with the URL; do not reset a valid deep link to Dashboard during initial session restoration.
- Loading states must preserve the authenticated application frame (sidebar and top bar) and use a page-specific, responsive skeleton matching the destination module. Never show the Dashboard skeleton for another module's lazy load.
- Settings appearance mode, theme-style and accent-palette choices use responsive grids with consistent visible spacing between cards and between adjacent settings sections.


## Guardian contact fields

In Student Management → Parents & Siblings, guardian full names may repeat, but a non-empty mobile number and a non-empty email address must each be unique within the school. Both fields are optional. When a duplicate is found, show the server field error directly beneath the matching input and explain that the user can enter another contact address or leave the field blank. Do not automatically merge or replace an existing guardian. Mobile formatting variants for the same Indian number must be treated as the same identifier; email matching is case-insensitive. Alternate mobile is not a Parent Login identifier.

## Staff Management roadmap

The approved product and implementation specification is [Staff Management — Product and Implementation Roadmap](../product/STAFF-MANAGEMENT-ROADMAP.md). The source-level Phase 0 baseline is recorded in [Staff Management — Existing Implementation Audit](../product/STAFF-MANAGEMENT-IMPLEMENTATION-AUDIT.md). The current page rebuild has begun; do not mark the roadmap complete from the new navigation shell alone. It is the source of truth for the phase order, seven School Admin workspace tabs, eight staff-profile tabs, all planned forms and required/optional fields, account/access behavior, assignment rules, validation and acceptance gates.

Before modifying Staff Management:
1. Audit and preserve the current employee CRUD, login provisioning, password reset, role assignment and permission-override behavior.
2. Map existing frontend/API/database behavior to the roadmap as Keep, Extend, Missing or Needs correction. Do not rebuild existing working behavior.
3. Implement the approved P0 foundation and teacher academic assignments before P1 attendance, leave and workload features.
4. Keep Teacher self-service as a separate future dashboard; do not mix it into the School Admin Staff Management tabs.
5. Apply the complete shared UX, responsive, theme, validation, toast, accessibility and backend authorization standards above.
6. Update Project Status only with verified implementation and test evidence. The roadmap itself is not evidence that a feature is complete.
