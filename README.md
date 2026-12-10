# Greddit

Greddit is an educational web application built with Go, Echo, and templ for server-side rendering. It stores data in PostgreSQL and uses sqlc to generate the Go code for database queries.

## Run with Docker Compose

Install Docker with the Compose plugin, then run:

```sh
docker compose --profile app up --build --wait
docker compose --profile app run --rm --no-deps app greddit-seed --local-demo
```

Open <http://localhost:8080>. Compose starts PostgreSQL, runs the Goose migrations, and starts the web app. Both published ports bind to the loopback interface. Run `docker compose --profile app down` to stop the stack and keep its database volume.

## Develop locally

Install Go 1.26, Docker Compose, and Task v3. Ensure that the Go binary directory is on your `PATH`. This is `GOBIN` when set and usually `$(go env GOPATH)/bin` otherwise.

```sh
task setup
task db:up
task migrate
task seed
task dev
```

`task setup` creates `.env` from the example when needed and installs the pinned CLI tools. `task dev` uses Air to generate and rebuild after changes to Go, templ, SQL, or bundled web assets. Apply migrations with `task migrate` and refresh the browser to see the rebuilt assets.

Use `task run` to run the server once, `task generate` to refresh generated files, `task build` to build `.bin/greddit`, and `task db:down` to stop PostgreSQL while keeping its data.

## Demo accounts

| Username | Password |
| --- | --- |
| `demo_alice` | `greddit-demo` |
| `demo_bob` | `greddit-demo` |

Open `/r/demo_golang` as a guest to read the Go discussion. Sign in as Bob and open `/subscriptions` to find the same post, then change a vote or reply. Open Alice's username to see her profile. The demo also includes a second community so the global feed and subscriptions feed show different posts.

The seeder accepts the local Compose database credentials and requires the `--local-demo` flag. It creates the demo set in a transaction. Repeating the command keeps the existing set. A conflicting username or community name rolls back the seed operation.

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

## Development plan

1. Verify the Go, Echo, templ, sqlc, and PostgreSQL toolchain.
2. Implement registration, sign-in, and server-side sessions.
3. Build communities, text posts, and public feeds.
4. Add votes, community subscriptions, and the subscriptions feed.
5. Implement comment threads and public user profiles.
6. Prepare demo data, deployment instructions, and project documentation.
7. Translate the Russian UI copy and application messages into English, set the page language to English, regenerate the templ files, and verify the build.
