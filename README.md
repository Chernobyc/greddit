# Greddit

Greddit is an educational web application built with Go, Echo, and templ for server-side rendering. It stores data in PostgreSQL and uses sqlc to generate the Go code for database queries.

## Run locally

Install Go 1.26, Docker Compose, and Task v3. Ensure that the Go binary directory is on your `PATH`. This is `GOBIN` when set and usually `$(go env GOPATH)/bin` otherwise.

```sh
task setup
task db:up
task migrate
task run
```

Open <http://localhost:8080>. By default, the application and the published PostgreSQL port are both accessible through the loopback interface.

Run `task generate` after changing SQL queries, migrations, or templates to refresh the generated Go files. Use `task test` to run the tests, `task build` to build `.bin/greddit`, and `task db:down` to stop PostgreSQL while keeping its data.

## Accounts and integration tests

Register at `/register`, then sign in at `/login`. You can sign out from the navigation bar. Open the community directory to create a community, then open its page to publish a text post. Posts appear in the community and global feeds. Sign in to vote on posts and subscribe to communities. The subscriptions feed shows posts from communities you follow. Each feed can be sorted by publication time or score. Open a post to read its discussion. Signed-in users can comment, reply to a top-level comment, and vote on posts and comments. When an author deletes a comment, its replies move to the top level. Select a username to see the author's public profile and posts. Votes and subscriptions update in place with HTMX, and both actions also work through regular form submissions.

Run `task test:integration` with Docker running to test accounts, communities, posts, votes, subscriptions, discussions, and profiles. Testcontainers starts a temporary PostgreSQL instance and Goose applies the project migrations.

## Generated documentation

- Run `task docs` to print the internal package reference from the current checkout. For one package, run `go doc -all ./internal/auth`.
- Run `task db:up`, `task migrate`, and `task docs:schema` to generate the PostgreSQL reference and ER diagram with SchemaSpy. Open `docs/schema/index.html`. The report reads the local Compose database and is ignored by Git.

## Development plan

1. Verify the Go, Echo, templ, sqlc, and PostgreSQL toolchain.
2. Implement registration, sign-in, and server-side sessions.
3. Build communities, text posts, and public feeds.
4. Add votes, community subscriptions, and the subscriptions feed.
5. Implement comment threads and public user profiles.
6. Prepare demo data, deployment instructions, and project documentation.
7. Translate the Russian UI copy and application messages into English, set the page language to English, regenerate the templ files, and verify the build.
