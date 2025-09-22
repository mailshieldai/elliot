# Migration: Clerk → WorkOS AuthKit

This guide describes how we migrated EliotSec from Clerk to WorkOS AuthKit across the Next.js frontend and the Go backend. It includes rollout steps, configuration, verification, and rollback instructions.

## Overview

- Frontend: Replace Clerk with WorkOS AuthKit using `@workos-inc/authkit-nextjs`.
- Backend: Validate WorkOS JWTs using WorkOS JWKS and issuer.
- Env: Add WorkOS keys; remove Clerk keys.
- Tests: Add backend JWT integration test using a local JWKS.

## Prerequisites

- WorkOS account and a configured project
- `WORKOS_CLIENT_ID` and `WORKOS_API_KEY`
- Redirect URI configured in WorkOS: `http://localhost:3001/callback` (dev)

## Frontend Changes (Next.js 15)

1) Dependencies

- Removed: `@clerk/nextjs`, `@clerk/themes`
- Added: `@workos-inc/authkit-nextjs`

2) Providers and Middleware

- `src/components/providers.tsx` now wraps the app in `AuthKitProvider`.
- `src/middleware.ts` replaced with `authkitMiddleware`, protecting routes and allowing unauthenticated access to `/`, `/sign-in`, `/sign-up`, and `/callback`.

3) Routes

- New: `app/sign-in/route.ts`, `app/sign-up/route.ts`, `app/callback/route.ts`.
- Removed: Clerk UI routes under `app/sign-in/[[...]]` and `app/sign-up/[[...]]`.

4) Header and Pages

- `components/header.tsx` uses `useAuth()` from AuthKit; replaces Clerk’s `UserButton` with a minimal Sign Out button.
- `app/page.tsx` and `app/dashboard/page.tsx` use `withAuth()` to determine login state and redirect to `/sign-in` if unauthenticated.

5) Server Actions

- `src/lib/actions/scan.ts` now uses `withAuth()` to obtain `{ user, accessToken }` and sends `Authorization: Bearer <accessToken>` to the backend.

6) Environment Variables (Frontend)

Set in `frontend/apps/web/.env.local` (example in `.env.example`):

```env
WORKOS_CLIENT_ID=client_xxx
WORKOS_API_KEY=sk_test_xxx
WORKOS_COOKIE_PASSWORD=32+_characters_long_random_secret
NEXT_PUBLIC_WORKOS_REDIRECT_URI=http://localhost:3001/callback
NEXT_PUBLIC_API_URL=http://localhost:8080
```

## Backend Changes (Go + Fiber)

1) Middleware

- New function: `NewWorkOSJWTMiddlewareFromEnv()` in `backend/internal/middleware/auth.go`.
- Reads `WORKOS_CLIENT_ID`, `WORKOS_JWKS_URL` (defaults to `https://api.workos.com/sso/jwks/${WORKOS_CLIENT_ID}`), `WORKOS_ISSUER` (defaults to `https://api.workos.com/`), and `WORKOS_AUDIENCE` (defaults to `WORKOS_CLIENT_ID`).
- Keeps `AUTH_DISABLED=true` bypass for local/dev only.

2) App Wiring

- `backend/cmd/api/main.go` uses the WorkOS middleware for all protected routes.

3) Environment Variables (Backend)

Set in root `.env` (example provided):

```env
WORKOS_CLIENT_ID=client_xxx
WORKOS_JWKS_URL=https://api.workos.com/sso/jwks/${WORKOS_CLIENT_ID}
WORKOS_ISSUER=https://api.workos.com/
WORKOS_AUDIENCE=${WORKOS_CLIENT_ID}
```

## Integration Tests

- Added `backend/test/auth_workos_test.go` to verify JWT validation via a local JWKS server and a signed RS256 token.

## Rollout Steps

1) Configure WorkOS project and redirect URIs in WorkOS dashboard.
2) Update environment variables using the provided `.env.example` files.
3) Install frontend deps and remove Clerk packages:

```bash
cd frontend/apps/web
bun remove @clerk/nextjs @clerk/themes
bun add @workos-inc/authkit-nextjs
```

4) Build and run locally:

```bash
make dev
```

5) Verify:

- Sign-in redirects to WorkOS.
- Dashboard requires auth.
- Starting a scan sends `Authorization: Bearer <token>` to backend and succeeds.

## Rollback Instructions

To revert to Clerk:

1) Restore previous Git commit or re-add Clerk dependencies and code paths:
   - Reinstall `@clerk/nextjs`, `@clerk/themes`.
   - Revert `src/middleware.ts`, `app/sign-in`, `app/sign-up`, `components/header.tsx`, and server actions to Clerk versions.
2) Swap backend middleware call to `NewClerkJWTMiddlewareFromEnv()`.
3) Restore Clerk environment variables and remove WorkOS envs.
4) Redeploy.

## Security Notes

- Keep `WORKOS_COOKIE_PASSWORD` secret and minimum 32 characters.
- Restrict CORS (`CORS_ALLOW_ORIGINS`) to trusted origins.
- Never enable `AUTH_DISABLED` in production.

## References

- WorkOS AuthKit for Next.js and JWKS endpoints.

