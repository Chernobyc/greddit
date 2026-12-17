package webhttp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	csrfField       = "_csrf"
	csrfNonceSize   = 16
	csrfPayloadSize = 8 + csrfNonceSize
	guestLifetime   = 30 * time.Minute
)

type csrfContextKey struct{}

// CSRF issues and checks tokens for the current browser session.
type CSRF struct {
	key    [32]byte
	secure bool
	now    func() time.Time
}

// NewCSRF uses a process-local key when no deployment key is configured.
func NewCSRF(encodedKey string, secure bool) (*CSRF, error) {
	csrf := &CSRF{secure: secure, now: time.Now}
	if encodedKey == "" {
		rand.Read(csrf.key[:])
		return csrf, nil
	}
	key, err := base64.StdEncoding.Strict().DecodeString(encodedKey)
	if err != nil || len(key) != len(csrf.key) {
		return nil, errors.New("CSRF_SIGNING_KEY must encode 32 bytes in standard base64")
	}
	copy(csrf.key[:], key)
	return csrf, nil
}

type formSession struct {
	signer        *CSRF
	response      http.ResponseWriter
	binding       string
	authenticated bool
	token         string
}

// Middleware installs the binding after session authentication.
func (s *CSRF) Middleware(session func(*echo.Context) string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			request := c.Request()
			binding := session(c)
			state := &formSession{
				signer: s, response: c.Response(), binding: binding,
				authenticated: binding != "",
			}
			if state.authenticated {
				c.Response().Header().Set("Cache-Control", "no-store")
			} else if cookie, err := request.Cookie(s.guestCookieName()); err == nil && validGuestBinding(cookie.Value) {
				state.binding = cookie.Value
			}
			c.SetRequest(request.WithContext(context.WithValue(request.Context(), csrfContextKey{}, state)))
			return next(c)
		}
	}
}

func (s *CSRF) guestCookieName() string {
	if s.secure {
		return "__Host-greddit_csrf"
	}
	return "greddit_csrf"
}

func validGuestBinding(value string) bool {
	if len(value) != base64.RawURLEncoding.EncodedLen(csrfNonceSize) {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	return err == nil && len(decoded) == csrfNonceSize
}

// FormToken returns a token for the current response, creating a guest binding
// only when a form is rendered. The renderer buffers HTML before sending it.
func FormToken(ctx context.Context) string {
	state, _ := ctx.Value(csrfContextKey{}).(*formSession)
	if state == nil {
		return ""
	}
	if state.token != "" {
		return state.token
	}
	state.response.Header().Set("Cache-Control", "no-store")
	if state.binding == "" {
		var nonce [csrfNonceSize]byte
		rand.Read(nonce[:])
		state.binding = base64.RawURLEncoding.EncodeToString(nonce[:])
		http.SetCookie(state.response, &http.Cookie{ //nolint:gosec // Secure follows the configured transport profile.
			Name: state.signer.guestCookieName(), Value: state.binding,
			Path: "/", MaxAge: int(guestLifetime.Seconds()), HttpOnly: true,
			SameSite: http.SameSiteLaxMode, Secure: state.signer.secure,
		})
	}
	state.token = state.issue()
	return state.token
}

func (state *formSession) issue() string {
	var payload [csrfPayloadSize]byte
	if !state.authenticated {
		binary.BigEndian.PutUint64(payload[:8], uint64(state.signer.now().Add(guestLifetime).Unix())) //nolint:gosec // Current UNIX time is positive.
	}
	rand.Read(payload[8:])
	return base64.RawURLEncoding.EncodeToString(state.tag(payload[:]))
}

func (state *formSession) tag(payload []byte) []byte {
	mac := hmac.New(sha256.New, state.signer.key[:])
	kind := "guest:"
	if state.authenticated {
		kind = "session:"
	}
	_, _ = mac.Write([]byte(kind))
	_, _ = mac.Write([]byte(state.binding))
	_, _ = mac.Write(payload)
	return mac.Sum(append([]byte(nil), payload...))
}

func (state *formSession) valid(value string) bool {
	if state == nil || state.binding == "" || len(value) != base64.RawURLEncoding.EncodedLen(csrfPayloadSize+sha256.Size) {
		return false
	}
	token, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(token) != csrfPayloadSize+sha256.Size || !hmac.Equal(token, state.tag(token[:csrfPayloadSize])) {
		return false
	}
	return state.authenticated || binary.BigEndian.Uint64(token[:8]) > uint64(state.signer.now().Unix()) //nolint:gosec // Current UNIX time is positive.
}
