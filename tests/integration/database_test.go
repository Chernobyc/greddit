//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"database/sql"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

const testDBName = "greddit_test"

type testDatabase struct {
	*pgxpool.Pool
	admin        *pgxpool.Pool
	seedDSN      string
	seedPassword string
}

func startDatabase(t *testing.T) *testDatabase {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()

	appPassword, seedPassword, migratorPassword := rand.Text(), rand.Text(), rand.Text()
	container, err := postgres.Run(ctx, "postgres:17.9",
		postgres.WithDatabase(testDBName),
		postgres.WithPassword(rand.Text()),
		postgres.WithInitScripts("../../scripts/init-db.sh"),
		testcontainers.WithEnv(map[string]string{
			"APP_DB_PASSWORD": appPassword, "SEED_DB_PASSWORD": seedPassword, "MIGRATOR_DB_PASSWORD": migratorPassword,
		}),
		postgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	roleDSN := func(user, password string) string {
		t.Helper()
		address, err := url.Parse(dsn)
		if err != nil {
			t.Fatal("invalid fixture database URL")
		}
		address.User = url.UserPassword(user, password)
		return address.String()
	}
	db, err := sql.Open("pgx", roleDSN("greddit_migrator", migratorPassword))
	if err != nil {
		t.Fatal("open fixture migration connection")
	}
	defer db.Close()
	migrator, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("../../migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		t.Fatal(err)
	}
	adminConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("parse fixture admin configuration")
	}
	adminConfig.ConnConfig.RuntimeParams["search_path"] = "greddit, pg_temp"
	admin, err := pgxpool.NewWithConfig(ctx, adminConfig)
	if err != nil {
		t.Fatal("open fixture admin connection")
	}
	t.Cleanup(admin.Close)
	pool, err := pgxpool.New(ctx, roleDSN("greddit_app", appPassword))
	if err != nil {
		t.Fatal("open fixture application connection")
	}
	t.Cleanup(pool.Close)
	return &testDatabase{
		Pool: pool, admin: admin, seedDSN: roleDSN("greddit_seed", seedPassword), seedPassword: seedPassword,
	}
}

func runSeed(t *testing.T, db *testDatabase) (string, error) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "go", "run", "./cmd/seed", "--local-demo")
	command.Dir = "../.."
	command.Env = append(os.Environ(),
		"DATABASE_URL="+db.seedDSN, "SEED_DB_PASSWORD="+db.seedPassword, "POSTGRES_DB="+testDBName)
	output, err := command.CombinedOutput()
	return string(output), err
}

func requireSeedSuccess(t *testing.T, db *testDatabase) string {
	t.Helper()
	output, err := runSeed(t, db)
	if err != nil {
		t.Fatalf("seed command failed: %v\n%s", err, output)
	}
	return output
}

func TestDemoSeedSignIn(t *testing.T) {
	db := startDatabase(t)
	requireSeedSuccess(t, db)
	send := testBrowser(t, db)
	login := send(http.MethodPost, "/login",
		url.Values{"username": {"demo_alice"}, "password": {"greddit-demo-local"}}, nil, false)
	expectResponse(t, login, http.StatusSeeOther, "/")
	cookie := responseCookie(t, login)
	expectResponse(t, send(http.MethodGet, "/account", nil, cookie, false), http.StatusOK, "")
	expectResponse(t, send(http.MethodPost, "/account/username", url.Values{
		"username": {"fixture_renamed"}, "current_password": {"greddit-demo-local"},
	}, cookie, false), http.StatusSeeOther, "/account")

	var postID int64
	if err := db.QueryRow(t.Context(), "SELECT min(id) FROM posts").Scan(&postID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(t.Context(), "DELETE FROM posts WHERE id = $1", postID); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := db.QueryRow(t.Context(), "SELECT count(*) FROM posts").Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if output := requireSeedSuccess(t, db); !strings.Contains(output, "already completed") {
		t.Fatal("seed did not report prior completion")
	}
	var unchanged bool
	if err := db.QueryRow(t.Context(), `
		SELECT EXISTS (SELECT 1 FROM users WHERE username = 'fixture_renamed')
		   AND NOT EXISTS (SELECT 1 FROM users WHERE username = 'demo_alice')
		   AND NOT EXISTS (SELECT 1 FROM posts WHERE id = $1)
		   AND (SELECT count(*) FROM posts) = $2
	`, postID, remaining).Scan(&unchanged); err != nil || !unchanged {
		t.Fatalf("rerunning the seeder changed fixtures: %v", err)
	}
}

func TestSeedRefusesPopulatedDatabase(t *testing.T) {
	db := startDatabase(t)
	signInUser(t, testBrowser(t, db), "existing_user")
	output, err := runSeed(t, db)
	if err == nil || !strings.Contains(output, "requires an empty database") {
		t.Fatalf("expected refusal to seed: %v\n%s", err, output)
	}
	var preserved bool
	if err := db.admin.QueryRow(t.Context(), `
		SELECT count(*) = 1 AND min(username) = 'existing_user'
		   AND NOT EXISTS (SELECT 1 FROM demo_seed_completion)
		FROM users
	`).Scan(&preserved); err != nil || !preserved {
		t.Fatalf("existing dataset was changed: %v", err)
	}
}

func TestSeedRollsBackOnFailure(t *testing.T) {
	db := startDatabase(t)
	if _, err := db.admin.Exec(t.Context(), "ALTER TABLE posts ADD CONSTRAINT fixture_failure CHECK (false)"); err != nil {
		t.Fatal(err)
	}
	output, err := runSeed(t, db)
	if err == nil || !strings.Contains(output, "fixture_failure") {
		t.Fatalf("expected fixture constraint failure: %v\n%s", err, output)
	}
	var empty bool
	if err := db.admin.QueryRow(t.Context(), `
		SELECT NOT (SELECT populated FROM demo_seed_population)
		   AND NOT EXISTS (SELECT 1 FROM demo_seed_completion)
	`).Scan(&empty); err != nil || !empty {
		t.Fatalf("failed seed left records behind: %v", err)
	}
	if _, err := db.admin.Exec(t.Context(), "ALTER TABLE posts DROP CONSTRAINT fixture_failure"); err != nil {
		t.Fatal(err)
	}
	requireSeedSuccess(t, db)
}

func TestDatabasePrivileges(t *testing.T) {
	db := startDatabase(t)
	seed, err := pgxpool.New(t.Context(), db.seedDSN)
	if err != nil {
		t.Fatal("open fixture seed connection")
	}
	defer seed.Close()
	for _, login := range []struct {
		name  string
		pool  *pgxpool.Pool
		extra []string
	}{
		{"greddit_app", db.Pool, []string{"SELECT * FROM demo_seed_completion", "UPDATE users SET id = id"}},
		{"greddit_seed", seed, []string{"SELECT password_hash FROM users", "SELECT * FROM sessions", "UPDATE posts SET body = body", "DELETE FROM users"}},
	} {
		t.Run(login.name, func(t *testing.T) {
			var user, schema string
			if err := login.pool.QueryRow(t.Context(), "SELECT current_user, current_schema()").Scan(&user, &schema); err != nil {
				t.Fatal(err)
			}
			if user != login.name || schema != "greddit" {
				t.Fatalf("unexpected database identity %q in schema %q", user, schema)
			}
			tests := []string{
				"CREATE TABLE privilege_probe (id int)", "CREATE TABLE public.privilege_probe (id int)",
				"CREATE ROLE privilege_probe", "SELECT * FROM goose_db_version", "TRUNCATE posts",
				"ALTER TABLE posts ADD COLUMN privilege_probe int",
			}
			for _, statement := range append(tests, login.extra...) {
				assertDatabaseDenial(t, login.pool, statement)
			}
		})
	}
	var owned bool
	if err := db.admin.QueryRow(t.Context(), `
		SELECT EXISTS (
		    SELECT FROM pg_tables
		    WHERE schemaname = 'greddit' AND tablename = 'goose_db_version' AND tableowner = 'greddit_migrator'
		) AND NOT EXISTS (
		    SELECT FROM pg_roles
		    WHERE rolname IN ('greddit_app', 'greddit_seed', 'greddit_migrator') AND
		        (rolsuper OR rolcreaterole OR rolcreatedb OR rolbypassrls)
		)
	`).Scan(&owned); err != nil || !owned {
		t.Fatalf("unexpected migration ownership or role attributes: %v", err)
	}
}

func assertDatabaseDenial(t *testing.T, pool *pgxpool.Pool, statement string) {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	_, err = tx.Exec(t.Context(), statement)
	if pgErr, ok := err.(*pgconn.PgError); !ok || pgErr.Code != "42501" {
		t.Errorf("expected insufficient privilege for %q, got %v", statement, err)
	}
}
