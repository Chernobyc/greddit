#!/bin/sh
(
set -eu

: "${MIGRATOR_DB_PASSWORD:?Set MIGRATOR_DB_PASSWORD}"
: "${APP_DB_PASSWORD:?Set APP_DB_PASSWORD}"
: "${SEED_DB_PASSWORD:?Set SEED_DB_PASSWORD}"

case "$POSTGRES_USER" in
    greddit_migrator|greddit_app|greddit_seed)
        echo "Choose a separate PostgreSQL administrator login." >&2
        exit 1
        ;;
esac

if [ "$POSTGRES_PASSWORD" = "$MIGRATOR_DB_PASSWORD" ] ||
   [ "$POSTGRES_PASSWORD" = "$APP_DB_PASSWORD" ] ||
   [ "$POSTGRES_PASSWORD" = "$SEED_DB_PASSWORD" ] ||
   [ "$MIGRATOR_DB_PASSWORD" = "$APP_DB_PASSWORD" ] ||
   [ "$MIGRATOR_DB_PASSWORD" = "$SEED_DB_PASSWORD" ] ||
   [ "$APP_DB_PASSWORD" = "$SEED_DB_PASSWORD" ]; then
    echo "Use a different password for each PostgreSQL login." >&2
    exit 1
fi

psql -X --no-password --set=ON_ERROR_STOP=1 --username="$POSTGRES_USER" --dbname="$POSTGRES_DB" <<'SQL'
\getenv database POSTGRES_DB
\getenv migrator_password MIGRATOR_DB_PASSWORD
\getenv app_password APP_DB_PASSWORD
\getenv seed_password SEED_DB_PASSWORD

BEGIN;
SET LOCAL log_min_error_statement = 'panic';
CREATE ROLE greddit_migrator LOGIN PASSWORD :'migrator_password';
CREATE ROLE greddit_app LOGIN PASSWORD :'app_password';
CREATE ROLE greddit_seed LOGIN PASSWORD :'seed_password';

REVOKE CONNECT, TEMPORARY ON DATABASE :"database" FROM PUBLIC;
GRANT CONNECT ON DATABASE :"database" TO greddit_migrator, greddit_app, greddit_seed;
REVOKE ALL ON SCHEMA public FROM PUBLIC;

CREATE SCHEMA greddit AUTHORIZATION greddit_migrator;
GRANT USAGE ON SCHEMA greddit TO greddit_app, greddit_seed;
ALTER ROLE greddit_migrator IN DATABASE :"database" SET search_path TO greddit, pg_temp;
ALTER ROLE greddit_app IN DATABASE :"database" SET search_path TO greddit, pg_temp;
ALTER ROLE greddit_seed IN DATABASE :"database" SET search_path TO greddit, pg_temp;
COMMIT;
SQL

)
