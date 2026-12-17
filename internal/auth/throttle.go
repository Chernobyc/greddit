package auth

import (
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/abuse"
	"github.com/Chernobyc/greddit/internal/securitylog"
	"github.com/Chernobyc/greddit/internal/users"
	"github.com/Chernobyc/greddit/internal/webhttp"
)

type credentialLimits struct {
	source  *abuse.Limiter
	account *abuse.Limiter
}

// ErrPasswordCapacity is a temporary capacity rejection with a safe message.
var ErrPasswordCapacity = echo.NewHTTPError(http.StatusServiceUnavailable, "Password processing is busy. Try again shortly.")

func newCredentialLimits() credentialLimits {
	return credentialLimits{
		source:  abuse.New(30, 15*time.Minute),
		account: abuse.New(5, 15*time.Minute),
	}
}

// credentialForm charges the source even when the form or account is rejected.
func (h *Handler) credentialForm(limits credentialLimits, fields ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			_, wait := limits.source.Reserve(h.peers.SourceIP(c.Request()))
			err := webhttp.CheckForm(c, fields...)
			if wait > 0 {
				username := c.Request().PostForm.Get("username")
				return abuse.TooManyRequests(c, max(wait, limits.account.Delay(username)))
			}
			if err != nil {
				return err
			}
			return next(c)
		}
	}
}

func reserveCredentialFailure(c *echo.Context, limits credentialLimits, username string) (func(), error) {
	if !users.ValidUsername(username) {
		return func() {}, nil
	}
	release, wait := limits.account.Reserve(username)
	if wait > 0 {
		return nil, abuse.TooManyRequests(c, wait)
	}
	return release, nil
}

func (h *Handler) registrationLimit(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if _, wait := h.registrations.Reserve(h.peers.SourceIP(c.Request())); wait > 0 {
			return abuse.TooManyRequests(c, wait)
		}
		return next(c)
	}
}

// LimitAccount charges the signed-in account before the mutation runs.
func LimitAccount(limit *abuse.Limiter) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if _, wait := limit.Reserve(strconv.FormatInt(CurrentUser(c).ID, 10)); wait > 0 {
				return abuse.TooManyRequests(c, wait)
			}
			return next(c)
		}
	}
}

// passwordSlot reserves capacity until the handler finishes password work.
func (h *Handler) passwordSlot(c *echo.Context) (func(), error) {
	if err := c.Request().Context().Err(); err != nil {
		return nil, err
	}
	select {
	case h.passwordWork <- struct{}{}:
		return func() { <-h.passwordWork }, nil
	default:
		securitylog.Event(c, "rate_limit", "denied", "password_capacity", CurrentUser(c).ID)
		return nil, ErrPasswordCapacity
	}
}
