# Differential Security Review — RBAC & Auth Changes

## Scope and coverage limits

- Repository has **no commits** (`git status`: `No commits yet on master`; every path is `??`). `git diff` and `git log` are empty, so there is no baseline to diff against.
- Review method: direct inspection of the working-tree files changed for the RBAC/auth work, plus the route table and existing tests.
- Not covered: runtime DAST, dependency audit, browser execution. Confidence is code-level unless noted.

## Changed surface (audited files)

| Area | File | Risk |
|---|---|---|
| JWT middleware | `handlers/authn/authn.go` | HIGH |
| Auth handlers + plan | `handlers/authn/accounts.go` | HIGH |
| Route gates | `routes/api.go`, `routes/web.go` | HIGH |
| Envelope | `support/api/envelope.go` | LOW |
| Tenant scoping | `support/scope/scope.go` | HIGH |
| Frontend client/interceptor | `resources/js/lib/api.ts` | HIGH |
| Declarative RBAC | `resources/js/lib/rbac.ts` | MEDIUM |
| 401/403 listener | `resources/js/components/ApiStatusListener.tsx` | MEDIUM |
| Owner shell guard | `resources/js/layouts/OwnerLayout.tsx` | MEDIUM |
| Admin guard | `resources/js/pages/Admin.tsx` | MEDIUM |
| Tests | `tests/feature/larisa_test.go` | LOW |

## Verified positive controls

- **Deny-by-default auth.** `authn.Authenticate` rejects missing, bad, or expired tokens with 401 (`handlers/authn/authn.go:31-53`).
- **Ingest token blocked on normal routes.** `claims.IngestOnly()` returns 401 (`handlers/authn/authn.go:40-42`); covered by `TestIngestScopedTokenIsRejected`.
- **Role read from DB, not token.** User is reloaded by `claims.Subject`; `Role` middleware uses `models.CurrentUser(r).Allows(...)`, so a forged `role` claim cannot elevate (`handlers/authn/authn.go:44-53,93-100`).
- **Tenant from token.** Tenant is loaded from `user.TenantID` and injected into context (`handlers/authn/authn.go:51-60`); path records resolve via `scope.Route` with `tenant_id` filter (`support/scope/scope.go:13-15`).
- **Cashier cannot void or restock.** `voids` and `restocks` now require `owner, pro` (`routes/api.go:49,62`); covered by `TestCashierCannotMutateInventoryOrVoid`.
- **Rate limiting.** `login` 10/min, `register` 5/min (`routes/api.go:36-37`).
- **Central 401/403.** `api.ts` clears session on 401 and emits `larisa:unauthorized`; emits `larisa:forbidden` on 403 (`resources/js/lib/api.ts:237-249`); `ApiStatusListener` redirects or toasts.
- **Declarative menu + guard.** `ownerNav` + `canReach` (`resources/js/lib/rbac.ts:26-92`); `OwnerLayout` redirects via `homeForRole`.

## Endpoints without a role gate (intended POS, but data exposure)

All routes are under `/v1`. `Authenticate` = token only; `Role` = owner/super admin; `Tier` = pro/premium.

| Method + path | Middleware | Cashier | Owner FREE | Owner PRO | Owner PREM | Risk note |
|---|---|---|---|---|---|---|
| GET `/products` | Authenticate | Allow | Allow | Allow | Allow | returns `hpp_amount` (M1) |
| GET `/products/{id}` | Authenticate | Allow | Allow | Allow | Allow | same HPP exposure |
| GET `/orders` | Authenticate | Allow | Allow | Allow | Allow | returns commission/net (M2) |
| GET `/orders/{order}` | Authenticate | Allow | Allow | Allow | Allow | same |
| POST `/orders` | Authenticate | Allow | Allow | Allow | Allow | trusts `promo_subsidy` (H2) |
| POST `/orders/{order}/voids` | Role+Tier | Deny | Deny | Allow | Allow | fixed |
| All `/products` writes | Role+Tier | Deny | Deny | Allow | Allow | ok |
| All `/raw-materials` reads/writes | Role+Tier | Deny | Deny | Allow | Allow | ok |
| POST `/raw-materials/{id}/restocks` | Role+Tier | Deny | Deny | Allow | Allow | fixed |
| GET `/reports/finance` | Role+Tier | Deny | Deny | Allow | Allow | ok |
| GET/PUT `/settings` | Role+Tier | Deny | Deny | Allow | Allow | ok |
| `/device-pairings` | Role+Premium | Deny | Deny | Deny | Allow | ok |

No endpoint mutates owner-only data without a role gate. The five Authenticate-only endpoints are the POS surface; their issue is field exposure, not a missing gate.

## Findings

### H1 — JWT stored in localStorage, no server-side revocation
- Evidence: `resources/js/lib/api.ts:142-160` (`larisa.session` in `localStorage`), `:214-218` bearer header; `handlers/authn/accounts.go` `Logout` returns `web.NoContent()` (no-op).
- Impact: any XSS reads the 12h bearer token (`sessionTTL`, `authn.go:23`) and acts as the user. Logout cannot revoke it server-side.
- Exploit: stored-XSS in any page → `localStorage.getItem('larisa.session')` → replay against `/v1/*` as OWNER.
- Fix: httpOnly Secure SameSite cookie session, strict CSP, shorter TTL, revocation (jti denylist).

### H2 — Client-supplied promo subsidy and external order id
- Evidence: `handlers/orders/orders.go:29-35` (`PromoSubsidy`, `ExternalOrderID` from body); `actions/orders.go:79-80` (subsidy copied into order, reduces `NetPayout`).
- Impact: a CASHIER can inflate `promo_subsidy` on `POST /orders`, lowering recorded `net_payout` (financial tampering / repudiation).
- Exploit: cashier posts an offline order with `promo_subsidy = gross_amount`; net payout records near zero.
- Fix: compute subsidy server-side or accept only from owner/ingest path; clamp `0 <= subsidy <= gross`.

### M1 — Cashier reads `hpp_amount`
- Evidence: `routes/api.go:44` (`GET /products` Authenticate-only); `handlers/products/products.go` `Stock.HPPAmount`.
- Impact: lowest-privilege role learns cost/margin.
- Fix: role-aware DTO omits `hpp_amount` for cashier.

### M2 — Cashier reads commission/net payout
- Evidence: `routes/api.go:46`; `models/order.go` `PlatformCommission`, `PromoSubsidy`, `NetPayout`, `TaxAmount`.
- Impact: revenue/commission disclosure to cashier.
- Fix: reduced POS order view for CASHIER.

### M3 — `/me` exposes tenant tax/commission to cashier
- Evidence: `handlers/authn/accounts.go:133-138` returns full `Tenant`.
- Impact: minor financial-config leak.
- Fix: trim tenant fields for CASHIER.

### M4 — `/admin` shell has no server guard; client guard is spoofable
- Evidence: `routes/web.go:46-47` (no middleware); `resources/js/pages/Admin.tsx:10-22` reads `localStorage` role.
- Impact: editing `larisa.session.user.role` to `SUPER_ADMIN` renders the admin shell. No admin API/data exists yet, so impact is limited, but the guard gives false assurance.
- Fix: server-guard `/admin` and future `/api/v1/admin/*` with SUPER_ADMIN; treat the client guard as UX only.

### M5 — Inertia pages are public shells; authorization is API-side
- Evidence: `routes/web.go` registers every page with no auth middleware; data comes from `/v1` which is guarded.
- Impact: acceptable for this token model, except `/admin` (M4). Document that direct page URLs are not a security boundary.

### M6 — Inconsistent envelope on one guard path
- Evidence: `handlers/authn/authn.go:77-79` still returns `web.Fail(larauth.ErrUnauthenticated)` when tenant is nil; success and other guards use the `api` envelope.
- Impact: contract inconsistency only; frontend handles by status. No security impact.

### Low
- L1: `planRequired.StatusCode()` is now dead code (`handlers/authn/authn.go:117-119`).
- L2: duplicate scope constants `models.ScopeIngestOnly` and `token.ScopeIngestOnly`.
- L3: `resolvePlan` POS-only for cashier is UI/plan only; `RequireTier` ignores role. Intended, but cashier back-office reach must stay closed by `Role`.
- L4: `refreshSession` returns stale session on 401 before the listener redirects (`api.ts:180-202`).
- L5: only framework default security headers (`X-Frame-Options`, `nosniff`); no CSP (`bootstrap/app.go` unchanged).
- L6: resource endpoints still return raw payloads while auth returns the envelope. Frontend is tolerant; migrate in Module 2 for one contract.

## Privilege-escalation checks

| Path | Result |
|---|---|
| CASHIER → owner-only route | Blocked (`Role`), tested |
| CASHIER → void / restock | Blocked after fix, tested |
| Forged token `role` claim | Blocked (role read from DB) |
| Forged token `tid` (cross-tenant) | Blocked (`user.TenantID != claims.Tenant` → 401) |
| Expired trial → pro back-office | Blocked (`EffectiveTier`), tested |
| INGEST_ONLY token → API | Blocked, tested |
| SUPER_ADMIN cross-tenant | Not possible: no cross-tenant endpoint; bypass is within own tenant |
| Client localStorage role edit | UI only; API still denies |

## Blast radius

- `authn.Authenticate` runs on every `/v1` secured route (~30). A regression here is global.
- `authn.Role` and `RequireTier` guard 13 back-office/POS-mutation routes.
- `api.ts request()` is the single network path for all pages; a 401/403 regression affects every screen.
- Verification: `rtk go test ./...` → 35 passed; `npm run check`, `npm run types:check`, `npm run build` pass.

## Test coverage gaps

- No test asserts cashier is denied `GET /raw-materials` / `/reports/finance` beyond existing owner-gate tests.
- No test asserts the 403 body envelope shape.
- No frontend tests for `ApiStatusListener`, the `Admin` guard, or the `api.ts` interceptor.
- No test for H2 (subsidy tampering) or M1/M2 field exposure.

## Recommendations (priority)

1. H1: httpOnly cookie session or strict CSP + revocation.
2. H2: server-authoritative promo subsidy; clamp/validate.
3. M1/M2/M3: role-aware DTOs strip cost/financial fields from CASHIER.
4. M4: server-guard `/admin` and future admin APIs.
5. M6/L1/L2/L6: finish envelope migration, remove dead code/duplicate constants.
6. Add negative tests for cashier field access and the 403 envelope.