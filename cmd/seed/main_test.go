package main

import "testing"

func TestIsLocalDemoDatabase(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
		want bool
	}{
		{"local Compose port", "postgres://greddit:greddit_local@localhost:5432/greddit?sslmode=disable", true},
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
			if got := isLocalDemoDatabase(tc.dsn); got != tc.want {
				t.Errorf("isLocalDemoDatabase = %t, want %t", got, tc.want)
			}
		})
	}
}
