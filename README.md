# Greddit

Start PostgreSQL with `docker compose up -d --wait db`, load the variables from .env.example into your shell, apply the migrations with Goose using `goose -dir migrations postgres "$DATABASE_URL" up`, and run `go run ./cmd/server` with Go 1.26. Open <http://127.0.0.1:18765>.
