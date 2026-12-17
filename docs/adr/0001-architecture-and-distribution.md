# ADR 0001 — Greddit architecture and distribution

**Status** — Accepted, partially superseded for authentication and sessions by [ADR 0002](0002-account-security.md)

**Date recorded** — 2026-12-15

## Context

Greddit is an educational discussion application inspired by Reddit. The college demonstration needs a complete workflow, from registration to publishing and discussing a post. Development speed, a small frontend, readable code, and a short list of dependencies take priority over scaling.

## Decision

### Application structure and interface

Use a layered modular monolith in Go 1.26 and Echo v5. Keep authentication, communities, posts, and comments in feature packages. Register routes and wire dependencies in `internal/app`. HTTP handlers parse requests and render responses. Services implement business rules and ownership checks. Generated sqlc code executes SQL through pgx and pgxpool. [HTTP wiring](../../internal/app/http.go) · [Go modules](../../go.mod) · [sqlc configuration](../../sqlc.yaml)

Render pages and fragments on the server with templ. Use Bootstrap for the visual layout and HTMX for interactions such as voting and subscriptions. Keep ordinary form submissions available for these actions. Embed browser assets in the server so that the demo build needs no separate frontend toolchain.[HTTP routes](../../README.md#http-routes) · [Embedded assets](../../web/static/embed.go)

### Scope, permissions, and persistence

The demo covers registration and login, public profiles, communities and subscriptions, a paginated feed, post and comment editing and deletion by authors, threaded comments, and voting. The permissions model uses authentication and resource ownership. Moderator roles and search are outside the current scope. This keeps the core workflow demonstrable without a role-management interface. [Demo workflow and routes](../../README.md#quick-start-for-the-demo)

Use PostgreSQL as the application data store, with explicit SQL queries and versioned Goose migrations. Keep schema constraints for data integrity and use transactions for changes that must succeed together, such as demo seeding. Apply migrations as an explicit step. The Go seeder requires an explicit local-demo flag and validates its target before writing data. [Migrations](../../migrations) · [Queries](../../queries) · [Demo seeder](../../cmd/seed/main.go)

### Authentication and local security

Hash passwords with bcrypt. Use opaque cookie sessions with randomly generated tokens and store token hashes in PostgreSQL. Session cookies use `HttpOnly` and `SameSite=Lax`. Wrap the Echo handler with Go's `http.CrossOriginProtection` for browser CSRF protection. The demonstration uses plain HTTP and publishes ports on loopback. A deployment beyond localhost would need TLS and a review of cookie and origin settings. [Authentication service](../../internal/auth/service.go) · [Session cookies](../../internal/auth/handler.go) · [HTTP wiring](../../internal/app/http.go)

### Development and demonstration

Use typed environment configuration, `log/slog`, and Echo request logging and panic recovery. Use Task for local commands, Air for hot reload, and Testcontainers for integration tests against PostgreSQL. pkgsite serves Go package documentation and an optional SchemaSpy Compose profile generates schema documentation. [Taskfile](../../Taskfile.yml) · [Configuration](../../internal/config/config.go) · [Development and testing](../../README.md#develop-locally)

Distribute the demo as source with a Dockerfile and Docker Compose configuration. The demo profile starts PostgreSQL, runs migrations, seeds sample data, and starts the app. On Windows 11, the documented path uses Docker Desktop with the WSL 2 backend. The instructor can build and run the demo without installing Go, Node.js, Task, or PostgreSQL on the host. A native executable would still need a separately provisioned PostgreSQL instance and a migration workflow. [Demo setup](../../README.md#quick-start-for-the-demo) · [Compose configuration](../../compose.yaml)

### Licensing and third-party materials

Greddit is distributed under the GNU General Public License, version 3 or later (`GPL-3.0-or-later`). The license was suggested by GitHub.[https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/licensing-a-repository?ref=arabroot.io] The README links to the full GPL text. Bundled libraries and separate programs retain their upstream license terms. [Project license notice](../../LICENSE.lic) · [README license section](../../README.md#license)

| Component | License or provenance |
| --- | --- |
| Bootstrap 5.3.9 | [MIT](../../web/static/BOOTSTRAP-LICENSE). Preserve the copyright and permission notice when distributing copies. |
| HTMX 2.0.10 | [BSD Zero Clause License](../../web/static/HTMX-LICENSE) (`0BSD`). The repository keeps the license text with the asset. |
| Go modules | Each module has its own upstream terms. [go.mod](../../go.mod) records module names and versions. |
| Community cover | [Generated for Greddit with OpenAI ImageGen](../sessions/main_session.md). ImageGen does not assign a standard license. Any project license grant for the image applies to the extent that the maintainer holds the necessary rights. |
| Container components | Alpine packages and Goose have their own terms. PostgreSQL and SchemaSpy run as separately pulled images. [Dockerfile](../../Dockerfile) · [Compose configuration](../../compose.yaml) |

## Consequences

- The application has one build and one HTTP entry point. Pages, fragments, and business modules are released together.
- Features use PostgreSQL for state and consistency. The demo environment needs a running container engine, but its host setup stays small.