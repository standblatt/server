# Architecture

Standblatt is one Go server with the SvelteKit app embedded, backed by PostgreSQL, built to run as stateless replicas on Kubernetes.

```mermaid
flowchart LR
  B[Browser SPA] -- REST / WebSocket --> S[standblatt server]
  K[Kiosk screen] -- REST / WebSocket --> S
  A[Print agent] -- long poll HTTPS --> S
  S -- pgx --> P[(PostgreSQL)]
  P -- LISTEN/NOTIFY --> S
```

## Repository layout

| Path | Content |
|---|---|
| `cmd/standblatt` | server entry point and janitors; `standblatt openapi` prints the API spec |
| `internal/domain` | rules without storage or HTTP: age categories, programme definitions, registration rules, results and awards, ranking, club competition, special prizes, lane syntax, amount in words |
| `internal/store` | handwritten pgx store; `migrations/*.sql` embedded and applied at startup |
| `internal/web` | HTTP: health checks, huma API under `/api`, admin panel, SPA fallback |
| `internal/permissions`, `internal/modules` | the only lists of the permissions and of the modules |
| `internal/mail` | builds mails as text and HTML and sends them by SMTP |
| `internal/docs` | PDF rendering with codeberg.org/go-pdf/fpdf |
| `internal/i18n` | gettext catalogs for documents and exports |
| `internal/realtime` | WebSocket hub fed by PostgreSQL `NOTIFY` |
| `web/` | SvelteKit 3 SPA (Svelte 5, Tailwind, TanStack Query, shadcn-svelte); the help pages in `web/src/help/` |
| `e2e/` | Playwright specs |
| `helm/` | Helm chart (values per environment live in the cluster's GitOps repo) |
| `docs/` | operations and development documentation (this folder) |

## Tenancy

A tenant is a club. Every tenant-scoped store method takes the tenant ID and every query filters on it; there is no row-level security. Join tables carry `tenant_id` with composite foreign keys. `internal/store/tenants_test.go` checks the isolation and must grow with every new table.

### Who checks access {#access-checks}

A request to `/api/…` passes these checks in this order, each in one place. The first one that refuses answers.

| # | Question | Code | Applies to | Refuses with |
|---|---|---|---|---|
| 1 | Who is calling? | `withSession` | everything below `/api/` | 401 for an unknown API token, 403 for a path no token reaches; an unknown cookie or helper link counts as not logged in |
| 2 | Is this on the list of the helper link, for its event and lanes? | `authorize`, list `helperOps` | helper links only | 403, 404 |
| 3 | Is the caller a member, with a second factor if the role needs one, and has the role (and the API token) one of the permissions of the operation? | `permissionGate` → `access` | every path with `{tenantId}` | 401, 404 for non-members, 403 |
| 4 | Is the module on? | `moduleGate` | operations of a module | 404 |
| 5 | Does the record belong to the club? | every query of `internal/store` filters by `tenant_id` | every record | 404 |

So a handler does **not** check access again. What an operation needs stands in its declaration, `Metadata: needs(module, permissions…)`, and the whole list is in `internal/web/testdata/permissions.txt`. The gate refuses when in doubt: an operation without declared permissions answers 500 to everybody, admins included.

A check inside a handler means that the operation needs something the gate cannot know:

- `s.access(ctx, tenantID, permission)`: the live WebSocket, which is not an API operation, and the export, which needs a second permission.
- `roleWithin`, `memberWithin`: nobody hands out or takes away more than they have themselves.
- `requireModule`: the module follows from the body or the kind of document, not from the path.
- `helperDocument`, `sameProgrammes`: what a helper link may print or change stands in the body.

Checks 3 and 5 are the real double protection: one asks whether the caller may do this, the other whether the record is theirs to see. The tests call every operation: `TestPermissionLeaks` (without and with its permissions, tokens, helper links), `TestSecondFactorEverywhere`, `TestAnonymousAccess`, `TestClubIsolation` (IDs of another club) and `TestGateRefusesUndeclared`.

## Authentication

Global users with bcrypt passwords; sessions in PostgreSQL keyed by the SHA-256 of the cookie token (`standblatt_session`, sliding 7 days, at most 30; 90 days with *Stay logged in*). Passkeys and FIDO2 security keys (`web/passkeys.go`, library go-webauthn) log in without a password, and then the key must verify the person, or as the second step after the password. A user has passkeys or an authenticator app, never both, and with either the password alone is not enough; the open challenges live in PostgreSQL so any replica can finish a login. Kiosk links and print agents use their own hashed tokens and never create a session; kiosk tokens also keep the secret and the display options, so the club can copy the link and its QR code again. The admin panel uses a stateless HMAC-signed cookie scoped to `/admin`.

### What the login protects {#login-security}

Master data of a club (names, birthdays, addresses, license numbers of its shooters) is only as safe as the logins of its members. What the code relies on, for reviews:

| Attacker | Protection | Code |
|---|---|---|
| has nothing | bcrypt, limits per name and address in PostgreSQL, same answer for unknown users | `web/auth.go` |
| runs a copied login page | passkeys are bound to the host name and origin; passwords and authenticator codes are not | `web/passkeys.go` |
| found a security key | the key checks PIN or biometrics, the server requires that flag on adding and on every login without the password; removing the key ends the other sessions | `web/passkeys.go` |
| copied a key or recorded an answer | challenges work once and for 5 minutes, the signature counter must rise, both checked atomically in PostgreSQL | `store/passkeys.go` |
| has a stolen session | adding or removing a passkey, changing the password or email and switching off the second factor need the password; a new passkey is announced by mail | `web/my.go` `checkPassword` |
| knows the password | needs the passkey or authenticator code as well, if the user has one; admins always need one, other roles when the club says so, and the club stays closed until then. A thief who is faster than the user can still set up a factor on an account without one; the user gets a mail. Adding a factor ends the other sessions, and a closed club gets no API token | `askPasskey`, `checkTOTP`, `secondFactorMissing`, `factorAdded` |
| reads the mailbox of the user | the reset link replaces only the password; passkeys and the authenticator app stay, the operator resets them for a user who lost theirs | `replacePassword`, `adminResetTOTP` |
| is a member of another club | every operation declares its permissions, every query filters by club, foreign IDs answer 404 | `permissionGate`, `TestClubIsolation` |
| has a helper link, kiosk link or API token | lists of allowed operations and scopes; none of them reaches the account | `helperOps`, `tokenRefusal` |
| runs another website | `SameSite=Lax` cookies, `http.CrossOriginProtection`, `frame-ancestors 'none'` | `web/server.go` |
| reads the database or a backup | passwords, sessions, API tokens and helper links are hashes, passkeys only public keys; authenticator secrets, kiosk and booking links and master data are in plain text | |

`passkeys_attack_test.go`, `isolation_test.go` and `permissions_test.go` play most of these through.

## Realtime

Handlers call `s.notify(ctx, tenant, event, topics…)` after a change, which runs `pg_notify`. Every replica holds one `LISTEN` connection and forwards the topics to the WebSocket clients of that tenant and event. The frontend (`web/src/lib/live.svelte.ts`) invalidates TanStack queries by topic; all event-scoped query keys start with `['tenants', t, 'events', e]`, so a reconnect simply invalidates that prefix. It reloads a list at once and then at most every two seconds (`refresh`). Rankings and statistics are computed from the database on every request on purpose: a cache could show an outdated ranking.

## Documents

`internal/docs` renders PDFs with fpdf's core Helvetica (cp1252), QR codes, Code 128 and Interleaved 2 of 5 barcodes. Reports are generic tables (`docs.Report`) rendered as PDF or CSV; a new report is a new case in `eventData.report` in `internal/web/reports.go`.

## Mails

`s.mail` puts a mail into the queue `mails` in PostgreSQL; `RunMails` of any replica claims it with `FOR UPDATE SKIP LOCKED`, sends it and deletes it. Claiming sets the next attempt already, so a mail survives a failing mail server and a stopped replica. An invitation and its mail are saved in one transaction.

## Printing

`print_jobs` is a queue in PostgreSQL. Agents long-poll `GET /api/agent/jobs/next`, which claims a job with `FOR UPDATE SKIP LOCKED`, and confirm it with `POST /api/agent/jobs/{id}`.
