## Fixed
- The SSO buttons on `/login` no longer redirect to `/api/auth/oidc/start` or `/api/auth/saml/start`, which are not registered in this build. They now show "SSO login is not supported in this build" (translated in the `id` and `zh` locales).

## Verification
- `npm run build` passes.
- `npm run check:svelte` reports the same 60 pre-existing errors / 70 warnings as `origin/main`; none come from `LoginView.svelte`.
