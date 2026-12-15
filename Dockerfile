FROM golang:1.26.0-alpine3.23 AS build

ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
RUN go install -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.27.0

COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN go build -trimpath -o /out/greddit ./cmd/server && \
    go build -trimpath -o /out/greddit-seed ./cmd/seed

FROM alpine:3.23.3
WORKDIR /app

COPY --from=build /out/greddit /out/greddit-seed /go/bin/goose /usr/local/bin/
COPY migrations ./migrations

USER 65534:65534
EXPOSE 8080
CMD ["/usr/local/bin/greddit"]
