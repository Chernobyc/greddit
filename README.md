# Greddit

Greddit is an educational web application built with Go, Echo, and templ for server-side rendering. It stores data in PostgreSQL and uses sqlc to generate the Go code for database queries.

## Develop locally

Install Go 1.26, Docker Compose, and Task v3. Ensure that the Go binary directory is on your `PATH`. This is `GOBIN` when set and usually `$(go env GOPATH)/bin` otherwise.

```sh
task setup
task db:up
task migrate
task run
```

Use `task run` to run the server once, `task generate` to refresh generated files, `task build` to build `.bin/greddit`, and `task db:down` to stop PostgreSQL while keeping its data.

- Run `task test` for Go tests and `task test:integration` for HTTP scenarios against a temporary PostgreSQL container. The integration suite applies the project migrations.
