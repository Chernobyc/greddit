// Package users defines the validation rules for user accounts.
package users

import "regexp"

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

// ValidUsername reports whether username has the format accepted at registration.
func ValidUsername(username string) bool {
	return usernamePattern.MatchString(username)
}
