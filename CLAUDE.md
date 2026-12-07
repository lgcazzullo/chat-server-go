## Commands

Run everything through the `Makefile` (`make help` lists the targets). The `Makefile` loads `.env` if present (values taken literally, no quotes), so `make run` and `make test-e2e` pick up `DATABASE_URL`, `JWT_SECRET`, `HTTP_ADDR` and `E2E_DATABASE_URL` from it; a `VAR=...` on the command line overrides it.

| Command | What it does |
| --- | --- |
| `make run DATABASE_URL=postgres://... JWT_SECRET=...` | Run the server. Applies pending migrations at startup. `JWT_SECRET` signs access tokens and must be at least 32 bytes. `HTTP_ADDR` defaults to `:8080`. `RATE_LIMIT_PER_IP` (default `20/15m`) and `RATE_LIMIT_PER_EMAIL` (default `5/15m`) cap register, login (failed attempts only, per email), resend-verification, forgot-password and reset-password (per IP only) attempts, as `<attempts>/<window>`. `TRUSTED_PROXIES` lists the IPs/CIDRs of reverse proxies whose `X-Forwarded-For` names the client (default none). `MAIL_DIR`, if set, makes the server write each mail (`{"to","kind","token"}`) as a JSON file into that directory instead of logging it. |
| `make db-up` / `make db-down` | Start / stop the local Postgres 16 from `compose.yaml` (data kept in the `pgdata` volume). Default URL: `postgres://chat:chat@localhost:5434/chat?sslmode=disable` (5434 to avoid other Postgres on 5432/5433); override with `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `POSTGRES_PORT`. |
| `make db-reset` / `make db-logs` / `make db-psql` | Delete the data volume / follow logs / open `psql` in the container. |
| `make build` | Build `bin/server`. |
| `make generate` | Regenerate sqlc code (each feature's `internal/<feature>/adapters/pg/sqlcgen`, as listed in `sqlc.yaml`) after editing migrations or a `queries.sql`. Never hand-edit `sqlcgen/`. |
| `make test` | Run every in-process test (unit, arch, e2e); not the smoke test. |
| `make test-arch` | Architecture rule tests only (fast, no database). |
| `make test-e2e` | E2E suite. Starts Postgres with testcontainers (needs Docker), or uses `E2E_DATABASE_URL` if set, e.g. `make test-e2e E2E_DATABASE_URL='postgres:///postgres?host=/var/run/postgresql'`. Runs at most `TEST_PARALLEL` (default 4) tests at once, so the per-test servers' argon2id hashing does not exhaust memory; also applies to `make test` and `make check`. |
| `make test-smoke` | Black-box smoke test (`test/smoke`, build tag `smoke`): builds `cmd/server`, starts the binary with env config and `MAIL_DIR` against a fresh database, waits for `/healthz`, walks register → verify → login → `/me`, then stops it with SIGTERM and requires a clean exit. Postgres as in `make test-e2e`. |
| `make fmt` / `make vet` / `make tidy` | gofmt, go vet, go mod tidy. |
| `make check` | Fail on unformatted code or stale/hand-edited `sqlcgen/` (`make check-generated`), then vet and run every test, smoke test included. Run before committing; CI runs it on every push and PR. |
| `make tools` | Install the sqlc version pinned in the `Makefile` (`SQLC_VERSION`). |
| `make clean` | Remove `bin/`. |

## Agent skills

### Issue tracker

Issues and specs live as local markdown files under `.scratch/<feature-slug>/`. Before starting or closing a ticket, read `docs/agents/issue-tracker.md`: closing one means ticking its checklist and adding an `**Implementado.**` block.

### Triage labels

Default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as a `Status:` line in each issue file. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
