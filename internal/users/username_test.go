package users

import (
	"strings"
	"testing"
)

func TestValidUsername(t *testing.T) {
	tests := []struct {
		name     string
		username string
		want     bool
	}{
		{name: "minimum length", username: "a_1", want: true},
		{name: "maximum length", username: strings.Repeat("a", 32), want: true},
		{name: "too short", username: "ab"},
		{name: "too long", username: strings.Repeat("a", 33)},
		{name: "uppercase", username: "Alice"},
		{name: "non-ASCII", username: "алиса"},
		{name: "punctuation", username: "ali-ce"},
		{name: "whitespace", username: "alice "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidUsername(tt.username); got != tt.want {
				t.Errorf("ValidUsername(%q) = %t, want %t", tt.username, got, tt.want)
			}
		})
	}
}
