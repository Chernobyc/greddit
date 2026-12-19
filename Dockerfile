FROM golangci/golangci-lint:v2.16.0-alpine@sha256:6f57a3cf4ec1cfcfc6d7f17eaf42b139372d760baa4b4ef11323d72d0be28ad5 AS lint-tool

FROM golang:1.26.12-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS go-base
ENV GOTOOLCHAIN=local
WORKDIR /src

FROM go-base AS tools
RUN apk add --no-cache git && git config --system --add safe.directory /src
COPY --from=lint-tool /usr/bin/golangci-lint /usr/local/bin/golangci-lint
RUN go install github.com/go-task/task/v3/cmd/task@v3.55.0
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
RUN go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
RUN apk add --no-cache curl
COPY go.mod go.sum ./
RUN go mod download && go install "github.com/a-h/templ/cmd/templ@$(go list -m -f '{{.Version}}' github.com/a-h/templ)"
COPY .golangci.yml Taskfile.yml sqlc.yaml ./
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
COPY queries ./queries
COPY scripts ./scripts
COPY tests ./tests
COPY web ./web

FROM go-base AS build

ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download
RUN go install -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.30.2

COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN go build -trimpath -o /out/greddit ./cmd/server && \
    go build -trimpath -o /out/greddit-seed ./cmd/seed

FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
RUN apk upgrade --no-cache
WORKDIR /app

COPY --from=build /out/greddit /out/greddit-seed /go/bin/goose /usr/local/bin/
COPY migrations ./migrations

USER 65534:65534
EXPOSE 8080
CMD ["/usr/local/bin/greddit"]
