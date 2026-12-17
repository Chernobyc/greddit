package auth

import (
	"strings"
	"testing"
)

func TestPasswordProfile(t *testing.T) {
	for _, length := range []int{14, 15, 128, 129} {
		want := length >= 15 && length <= 128
		if validPassword(strings.Repeat("a", length)) != want {
			t.Errorf("unexpected validation result at length %d", length)
		}
	}
	password := strings.Repeat("world ", 15)
	hash := HashPassword(password)
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") || hash == HashPassword(password) {
		t.Fatal("incorrect Argon2id profile or salt reuse")
	}
	if !VerifyPassword(hash, password) || VerifyPassword(hash, password+"я") {
		t.Fatal("verification must check the complete password")
	}
}

func BenchmarkVerifyPassword(b *testing.B) {
	const password = "benchmark password phrase"
	hash := HashPassword(password)
	b.ResetTimer()
	for b.Loop() {
		if !VerifyPassword(hash, password) {
			b.Fatal("password verification failed")
		}
	}
}
