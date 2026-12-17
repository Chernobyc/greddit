package webhttp

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestCSRFVerification(t *testing.T) {
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	signer, err := NewCSRF(key, false)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewCSRF(key, true)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_800_000_000, 0)
	signer.now = func() time.Time { return now }
	second.now = signer.now
	state := &formSession{signer: signer, binding: "guest"}
	token := state.issue()
	if !state.valid(token) || token == state.issue() {
		t.Fatal("expected independently randomized valid tokens")
	}
	restart := &formSession{signer: second, binding: state.binding}
	if !restart.valid(token) {
		t.Fatal("configured key does not survive restart")
	}
	for i, invalid := range []string{"", token[:10], token + "A", flipTokenFirstByte(token), strings.Repeat("\n", len(token))} {
		if state.valid(invalid) {
			t.Fatalf("invalid token %d passed", i)
		}
	}
	other := &formSession{signer: signer, binding: "another guest"}
	authenticated := &formSession{signer: signer, binding: state.binding, authenticated: true}
	if other.valid(token) || authenticated.valid(token) || state.valid(authenticated.issue()) {
		t.Fatal("token accepted with a different browser binding")
	}
	now = now.Add(guestLifetime)
	if state.valid(token) {
		t.Fatal("guest token did not expire")
	}
}

func TestCSRFRejectsInvalidConfiguredKey(t *testing.T) {
	for _, key := range []string{"bad", base64.StdEncoding.EncodeToString(make([]byte, 31)), strings.Repeat("!", 44)} {
		if _, err := NewCSRF(key, false); err == nil {
			t.Error("invalid deployment key was accepted")
		}
	}
}

func flipTokenFirstByte(token string) string {
	if token[0] == 'A' {
		return "B" + token[1:]
	}
	return "A" + token[1:]
}
