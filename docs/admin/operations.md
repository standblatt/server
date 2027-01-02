# Operations

## Logs

Standblatt writes JSON lines to stderr: startup, background work, warnings, errors and the audit log. When a request fails with a 500, the answer says no more than that; the cause is in the line `"msg":"request failed"`. `STANDBLATT_LOG_LEVEL=debug` adds more detail.

## Audit log

Lines with `"msg":"audit"` tell who did what. Every API operation writes one, reads as well as changes, successful or not, and so do refused API tokens and the actions in the admin panel. Only the requests that print agents, kiosk displays and open public rankings repeat all the time are at `debug` level. It is not an access log: static files, WebSocket connections and health checks are not in it; use the ingress for those. Opening a page of the app makes several API calls, so expect several lines.

| Field | Content |
| --- | --- |
| `op`, `status` | the API operation (as in `/api/docs`) and the HTTP status (499: the client closed the connection before the answer); `admin: …` for the admin panel |
| `actor` | `type` (`user`, `helper`, `agent`, `booking`, `operator`, `anonymous`), `id` and `name` |
| `apiToken` | ID of the API token, when one was used |
| `remote` | client address (needs `STANDBLATT_TRUST_PROXY` behind an ingress) |
| `tenantId`, `eventId`, `entryId`, … | the IDs in the path; `created` is the ID of a new object |
| `body` | what was sent; the previous values are in the earlier line of the same object |
| `fields` | only the names of the fields sent: for accounts, shooters, online booking, the training log, and bodies that failed validation |
| `bodyBytes` | only the size, for bodies over 16 KB |
| `before`, `after`, `results` | old and new state of results, awards, registrations and roles of members; present only when the change was saved |

Passwords, tokens and link secrets are never logged. Shooters appear only as `shooterId`; user names (which can be email addresses) and the names of helper links do appear. Free text such as the description of a reservation is logged as typed. A result import writes a further line for every result.

With Loki, for example every change of one entry's results:

```logql
{namespace="standblatt-production"} | json | msg="audit" | op="save-results" | entryId="1234"
```

Only the changes: add `| op!~"(get|list|search)-.*"`.

The server keeps nothing itself: how long the audit log lasts and who can change it is decided by where the logs are collected. A line is written after the change is saved, so a crash in between loses it; changes made directly in the database do not appear.

## Metrics

Prometheus metrics are served on `STANDBLATT_METRICS_LISTEN` (default `:9090`) at `/metrics`, on a separate port so they never leak through the ingress. The Helm chart can create a `PodMonitor`.

## Backups

All state is in PostgreSQL, including print jobs, sessions and realtime events. Back up the database (for example with the CloudNativePG backup of the cluster); the containers hold nothing worth saving.

## Updates

Deploy a newer image. Migrations run at startup, so a new version migrates the database before it serves requests. Read the [changelog](../../CHANGELOG.md) before upgrading.

Open browser tabs check for a new version every minute. They then show a *Reload* notice and load the new version on the next page change at the latest; kiosk displays reload by themselves.

## Background work

Every replica runs small janitors (expired sessions, links, invitations and pairings, old print jobs, requeueing unconfirmed jobs, mails that could not be sent). The reservation ticker announces reservation starts and ends every 30 seconds; a PostgreSQL advisory lock makes sure only one replica does it at a time.

Outgoing mails wait in the table `mails`. Every replica sends from it, at most four per second, and deletes a mail once the mail server took it. When sending fails, the log has `mail not sent, trying again later` and the mail goes out again after 1, 4, 9 … minutes, at most an hour; after a day it is given up (`mails given up`). `SELECT id, message->>'To', attempts, next_at FROM mails` shows what is waiting. The messages contain working invitation and password links until then, so treat the table like the passwords. If a replica is killed between sending and deleting, the mail is sent twice.
