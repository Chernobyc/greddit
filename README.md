# Greddit

Greddit is an educational web application built with Go, Echo, and templ for server-side rendering. It stores data in PostgreSQL and uses sqlc to generate the Go code for database queries.

## License

Greddit is distributed under the [GNU General Public License, version 3 or later](https://www.gnu.org/licenses/gpl-3.0.html) (GPL-3.0-or-later).

Bundled frontend libraries are distributed under their respective licenses.

- Bootstrap 5.3.9 is licensed under the [MIT License](web/static/BOOTSTRAP-LICENSE).
- HTMX 2.0.10 is licensed under the [BSD Zero Clause License (0BSD)](web/static/HTMX-LICENSE).

Go dependencies are distributed under their respective upstream licenses. Their versions are listed in [go.mod](go.mod).
All images were created using ImageGen; under the terms of use, OpenAI transfers the rights to the output, if any such rights exist.

## AI-Assisted Development

This project was largely developed with the assistance of OpenAI Codex. The initial implementation, tests, writing documentation and git tree rewriting (a little commit writing) were developed through an AI-assisted coding workflow using GPT-6.2 Astra (initial planning), GPT-6.2 Sol (implementation and other), GPT-6.3 Astra (git tree rewrite, follow-up planning).
The design decisions, safety constraints, source-code investigation, review prompts, and release direction were guided by the maintainer (Chernobyc).

Architectural decisions, requirements, and final code validation remain the responsibility of the maintainer (Chernobyc).

The disclosure of usage is also confirmed by the commit trail. The commit pattern is created using command alies
```sh
git config alias.ai-commit 'commit --trailer "Assisted-by: OpenAI Codex"'
```

Information about prompts and answers is located in directory /docs/sessions


## Quick start for the demo

**Windows 11.** Install Docker Desktop with the WSL 2 backend, then start Docker Desktop. If its menu offers **Switch to Linux containers**, select it. Open PowerShell in the extracted project folder containing `compose.yaml`. Docker Desktop runs the Linux containers directly from PowerShell without a separate Linux distribution. [Docker Desktop setup for Windows](https://docs.docker.com/desktop/setup/install/windows-install/) · [WSL 2 setup](https://docs.docker.com/desktop/features/wsl/)

**macOS and Linux.** Start Docker Desktop, or use Docker Engine with Compose on Linux. Open a terminal in the extracted project folder containing `compose.yaml`.

Copy `.env.example` to `.env` and set four distinct database passwords.
Run the command below on either platform. Compose provisions PostgreSQL,
applies migrations, seeds the demo and starts the web process.

```powershell
docker compose --profile demo up --build --wait
```

Open <http://localhost:18765> and sign in with either demo account.

| Username | Password |
| --- | --- |
| `demo_alice` | `greddit-demo-local` |
| `demo_bob` | `greddit-demo-local` |

Open `/r/demo_golang` as a guest to read the Go discussion. Sign in as Bob and open `/subscriptions` to find the same post, then change a vote or reply. Open Alice's username to see her profile. The demo includes six communities and enough posts to fill two pages of the global feed. Compare the newest and top-rated posts, then open Bob’s subscriptions to see his communities.

To stop the demo and keep its data, run `docker compose --profile demo down`.
Run the startup command again to resume. The seed command loads fixtures
once and leaves subsequent edits and deletions intact. Use
`docker compose --profile demo logs seed` to see the seed result.

## Development checks

With Git and Docker Compose installed, run the same quality checks as CI:

```sh
docker compose run --build --rm tools task check
git config --local core.hooksPath .githooks
```

The hook checks the staged snapshot. For changes to generator inputs or outputs,
it also regenerates and compares the output. Build the tools image on the first
run and let Docker Compose reuse it on subsequent runs.

Use `docker compose run --build --rm tools task fmt` to format Go and templ files,
and `docker compose run --build --rm tools task generate` to refresh sqlc and
templ output. Stage the generated changes with their inputs. Git stores text
files with LF, including on Windows checkout. Batch scripts use CRLF in the
working tree.

The CI workflow runs on pushes and pull requests. After the first successful
run, require the `quality`, `test`, `integration`, `security` and `image`
checks in the default branch ruleset. The nightly scan checks for newly reported
Go and runtime-image vulnerabilities. The image check reports all findings and
fails for high or critical findings with a published fix.

### Dependency updates

The Renovate workflow runs daily at 03:23 UTC and can also run manually. Enable
GitHub Dependabot alerts and set the repository secret `RENOVATE_TOKEN` to a
dedicated Renovate credential scoped to this repository. Grant it read access to
Dependabot alerts and write access to contents, pull requests, issues and
workflows so it can maintain the dashboard and update workflow files. Renovate
opens PRs for direct and indirect Go dependencies, images, GitHub Actions and
pinned CLI versions. Go update PRs include the tidied module files. Updates to templ or
sqlc also regenerate their checked-in output.

For the Bootstrap and HTMX files committed under `web/static`, use the
release version and the SHA-256 digest of the upstream minified asset:

```sh
docker compose run --build --rm tools sh scripts/update-vendored.sh bootstrap VERSION SHA256
docker compose run --build --rm tools sh scripts/update-vendored.sh htmx VERSION SHA256
```

Include any upstream license changes and update the version in the license
section in the same commit.

## Configure local ports and database credentials

Set four distinct values in the ignored `.env` file or the deployment
environment. The published ports default to 18765 for Greddit and 15439
for PostgreSQL.

| Variable | Database login and purpose |
| --- | --- |
| `POSTGRES_PASSWORD` | `POSTGRES_USER` initializes the database and creates roles |
| `MIGRATOR_DB_PASSWORD` | `greddit_migrator` owns the `greddit` schema and runs Goose |
| `APP_DB_PASSWORD` | `greddit_app` serves HTTP requests |
| `SEED_DB_PASSWORD` | `greddit_seed` inserts local fixtures and marks completion |

`POSTGRES_DB` selects the database name. For host-side development, set
`DATABASE_URL` to the database endpoint without embedded credentials. The
Task commands provide credentials for their assigned role.

The split-role setup starts from a fresh PostgreSQL volume. If the current
volume holds only disposable demo data, stop the stack and remove its
volume with `docker compose --profile demo down --volumes`. This deletes
all data in the project's Compose database. Populate the four variables in
`.env` and start the demo again.

## Develop locally

Install Go 1.26, Docker Compose, and Task v3. Ensure that the Go binary directory is on your `PATH`. This is `GOBIN` when set and usually `$(go env GOPATH)/bin` otherwise.

```sh
task setup
# Set the four database passwords in .env before starting PostgreSQL.
task db:up
task migrate
task seed
task dev
```

`task setup` creates `.env` from the example when needed and installs the pinned CLI tools. `task dev` uses Air to generate and rebuild after changes to Go, templ, SQL, or bundled web assets. Apply migrations with `task migrate` and refresh the browser to see the rebuilt assets.

Use `task run` to run the server once, `task generate` to refresh generated files, `task build` to build `.bin/greddit`, and `task db:down` to stop PostgreSQL while keeping its data.

For a containerized development stack without demo data, run `docker compose --profile app up --build --wait`. Run `task seed` with the server stopped. The seed command loads an empty database in one transaction and refuses an already populated database without a completion record.

For a readable security log, set up the private host directory before
starting the Compose stack. The [security log guide](docs/operations/security-logs.md)
covers setup, request IDs, manual monitoring and archiving.

## HTTP routes

| Method | Path | Access |
| --- | --- | --- |
| GET | `/`, `/communities`, `/r/:slug`, `/posts/:id`, `/u/:username` | Public |
| GET / POST | `/register`, `/login` | Public |
| POST | `/logout` | Signed in |
| GET | `/subscriptions`, `/communities/new`, `/r/:slug/posts/new` | Signed in |
| POST | `/communities`, `/r/:slug/posts`, `/r/:slug/subscribe`, `/r/:slug/unsubscribe` | Signed in |
| POST | `/posts/:id/vote`, `/posts/:id/comments`, `/comments/:id/vote` | Signed in |
| GET / POST | `/posts/:id/edit`, `/posts/:id/delete`, `/comments/:id/edit` | Author |
| POST | `/comments/:id/delete` | Author |

Feed pages accept `page` and `sort` query parameters. `sort=new` orders by publication time and `sort=top` orders by score. Votes and subscriptions update in place with HTMX and also work through regular form submissions. When an author deletes a comment, its replies move to the top level.

## Tests and generated documentation

- Run `task test` for Go tests and `task test:integration` for HTTP scenarios against a temporary PostgreSQL container. The integration suite applies the project migrations.
- Run `task docs` and open <http://127.0.0.1:6060/github.com/Chernobyc/greddit/internal/auth> to browse the local Go package documentation. Use `go doc -all ./internal/auth` for a terminal view.
- Run `task docs:schema` after migrating the local Compose database. Open `docs/schema/index.html` for the PostgreSQL reference and ER diagram. Git ignores the generated report.


### Session cookies with HTTPS

The local demo uses HTTP. Set `SESSION_COOKIE_SECURE=true` when serving the
site over HTTPS, including when a reverse proxy handles TLS. Configure the
HTTPS frontend before enabling the setting and preserve the original host
when forwarding requests to Greddit.

### Request limits and reverse proxies

Greddit tracks request limits per running server process. Sign-in and recovery
have separate budgets of five failed attempts per submitted username and
30 requests per source IP per 15 minutes. Registration allows five requests
per source IP per 15 minutes. Signed-in write budgets are five community
creations per hour, ten post writes and thirty comment writes per 15 minutes,
and sixty vote or subscription changes per minute. A 429 response includes
a rounded retry delay in seconds.

Set `TRUSTED_PROXIES` to a comma-separated list of IP addresses or CIDRs
when a trusted reverse proxy overwrites `X-Real-IP` with the original client
address. Restrict backend access to the intended proxy. Direct connections
use the socket peer by default. Configure HTTPS cookies independently.

The HTTP server uses a 32 KiB header limit and 128 KiB body limit. Forms can
enforce smaller limits. Header reads, request reads, response writes and idle
connections have timeouts of 5, 15, 20 and 60 seconds respectively. Handlers
have 15 seconds and database operations have up to 5 seconds within that
budget. The server allows 12 PostgreSQL connections and four concurrent
HTTP password operations per process.

### Browser request protection

Greddit requires a signed CSRF token for ordinary and HTMX form submissions.
Reload an expired guest form before resubmitting it. The single-instance demo
generates its signing key at startup. Set `CSRF_SIGNING_KEY` to a secret
32-byte value encoded in standard base64 to preserve tokens across restarts
or share signing across replicas. Keep the key outside the repository.

Greddit enforces a same-origin Content Security Policy. Set HSTS at the
HTTPS frontend when deploying the site over TLS.
