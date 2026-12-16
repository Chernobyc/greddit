package main

import "testing"

func TestLocalDemoPoolConfig(t *testing.T) {
	expected := demoDBSettings{User: "greddit", Password: "greddit_local", Database: "greddit"}
	tests := []struct {
		name string
		dsn  string
		want bool
	}{
		{"local Compose port", "postgres://greddit:greddit_local@localhost:15439/greddit?sslmode=disable", true},
		{"Docker service", "postgres://greddit:greddit_local@db:5432/greddit?sslmode=disable", true},
		{"local IPv6", "postgres://greddit:greddit_local@[::1]:5432/greddit?sslmode=disable", true},
		{"remote host", "postgres://greddit:greddit_local@db.example.org:5432/greddit?sslmode=disable", false},
		{"host override", "postgres://greddit:greddit_local@localhost:5432/greddit?sslmode=disable&host=db.example.org", false},
		{"other database", "postgres://greddit:greddit_local@localhost:5432/production?sslmode=disable", false},
		{"other credentials", "postgres://greddit:private@localhost:5432/greddit?sslmode=disable", false},
		{"Unix socket", "postgres:///greddit?sslmode=disable", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := localDemoPoolConfig(tc.dsn, expected)
			if got := err == nil; got != tc.want {
				t.Errorf("accepted target = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestLocalDemoPoolConfigReadsPostgresEnvironment(t *testing.T) {
	expected := demoDBSettings{User: "demo_owner", Password: "local@demo:/%&", Database: "demo_data"} //nolint:gosec // Fixture for URL escaping.
	t.Setenv("PGUSER", expected.User)
	t.Setenv("PGPASSWORD", expected.Password)
	t.Setenv("PGDATABASE", expected.Database)

	const dsn = "postgres://db:5432?sslmode=disable"
	if _, err := localDemoPoolConfig(dsn, expected); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PGDATABASE", "other_database")
	if _, err := localDemoPoolConfig(dsn, expected); err == nil {
		t.Fatal("accepted a different database")
	}
}
