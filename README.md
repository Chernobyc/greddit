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

Open <http://localhost:8080>. The start page shows the number of users in the database. A fresh database has zero users. By default, the application and the published PostgreSQL port are both accessible through the loopback interface.

Run `task generate` after changing SQL queries, migrations, or templates to refresh the generated Go files. Use `task test` to run the tests, `task build` to build `.bin/greddit`, and `task db:down` to stop PostgreSQL while keeping its data.
