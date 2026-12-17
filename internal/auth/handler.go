package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/abuse"
	"github.com/Chernobyc/greddit/internal/securitylog"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

const (
	sessionCookie  = "greddit_session"
	userContextKey = "greddit.auth.user"
)

// Handler serves the account forms and manages the browser's session cookie.
type Handler struct {
	service                     *Service
	secureCookie                bool
	peers                       abuse.ProxyTrust
	registrations               *abuse.Limiter
	loginLimits, recoveryLimits credentialLimits
	passwordWork                chan struct{}
}

// NewHandler connects the account forms to the account service.
func NewHandler(service *Service, secureCookie bool, peers abuse.ProxyTrust) *Handler {
	return &Handler{
		service: service, secureCookie: secureCookie, peers: peers,
		registrations: abuse.New(5, 15*time.Minute),
		loginLimits:   newCredentialLimits(), recoveryLimits: newCredentialLimits(),
		passwordWork: make(chan struct{}, 4),
	}
}

// RegisterRoutes adds the registration, login, and logout endpoints to Echo.
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	formLimit := middleware.BodyLimit(16 * 1024)
	e.GET("/register", h.showRegistration)
	e.POST("/register", h.register, h.registrationLimit, formLimit, webhttp.Form("username", "password"))
	e.GET("/login", h.showLogin)
	e.POST("/login", h.login, formLimit, h.credentialForm(h.loginLimits, "username", "password"))
	e.POST("/logout", h.logout, RequireUser, formLimit, webhttp.Form())
	e.POST("/logout-all", h.logoutAll, RequireUser, formLimit, webhttp.Form())
	e.GET("/account", h.showAccount, RequireUser)
	e.POST("/account/password", h.changePassword, RequireUser, formLimit, webhttp.Form("current_password", "new_password"))
	e.POST("/account/username", h.rename, RequireUser, formLimit, webhttp.Form("current_password", "username"))
	e.POST("/account/delete", h.deleteAccount, RequireUser, formLimit, webhttp.Form("current_password", "confirm"))
	e.GET("/recover", h.showRecovery)
	e.POST("/recover", h.recoverAccount, formLimit, h.credentialForm(h.recoveryLimits, "username", "code", "new_password"))
}

// LoadUser resolves the session cookie and makes the account available to CurrentUser.
func (h *Handler) LoadUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		user, err := h.service.SessionUser(c.Request().Context(), sessionToken(c))
		if err != nil {
			return err
		}
		c.Set(userContextKey, user)
		securitylog.SetAccount(c, user.ID)
		return next(c)
	}
}

// CurrentUser returns the account loaded by LoadUser or the zero User for a guest.
func CurrentUser(c *echo.Context) User {
	user, _ := c.Get(userContextKey).(User)
	return user
}

// RequireUser redirects guests to the login page, including for HTMX requests.
// Apply it after LoadUser.
func RequireUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if CurrentUser(c).Username == "" {
			securitylog.Event(c, "authorization", "denied", "session_required", 0)
			if webhttp.IsHTMX(c) {
				c.Response().Header().Set("HX-Redirect", "/login")
				return c.NoContent(http.StatusOK)
			}
			return c.Redirect(http.StatusSeeOther, "/login")
		}
		return next(c)
	}
}

func (h *Handler) showRegistration(c *echo.Context) error {
	return webhttp.Render(c, http.StatusOK, pages.Register(pages.AuthForm{}))
}

func (h *Handler) register(c *echo.Context) error {
	r := c.Request()
	form := pages.AuthForm{Username: r.PostForm.Get("username")}
	release, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer release()
	code, err := h.service.Register(r.Context(), form.Username, r.PostForm.Get("password"))
	switch {
	case err == nil:
		securitylog.Event(c, "registration", "success", "", 0)
		return showRecoveryCode(c, code)
	case errors.Is(err, errUsernameFormat):
		form.UsernameError = "Use 3 to 32 lowercase letters (a–z), digits, or underscores."
	case errors.Is(err, errUsernameTaken):
		form.UsernameError = "This username is already taken."
	case errors.Is(err, errPasswordLength):
		form.PasswordError = "Use 15 to 128 characters."
	default:
		return err
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.Register(form))
}

func (h *Handler) showLogin(c *echo.Context) error {
	return webhttp.Render(c, http.StatusOK, pages.Login(pages.AuthForm{}))
}

func (h *Handler) login(c *echo.Context) error {
	r := c.Request()
	form := pages.AuthForm{Username: r.PostForm.Get("username")}
	releaseAttempt, err := reserveCredentialFailure(c, h.loginLimits, form.Username)
	if err != nil {
		return err
	}
	var failedCredentials bool
	defer func() {
		if !failedCredentials {
			releaseAttempt()
		}
	}()
	releaseWork, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer releaseWork()
	token, expires, accountID, err := h.service.Login(r.Context(), form.Username, r.PostForm.Get("password"), sessionToken(c))
	failedCredentials = errors.Is(err, errCredentials)
	if errors.Is(err, errCredentials) {
		securitylog.Event(c, "login", "denied", "invalid_credentials", 0)
		form.Error = "Incorrect username or password."
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.Login(form))
	}
	if err != nil {
		securitylog.Event(c, "login", "error", "operation_failed", 0)
		return err
	}

	securitylog.Event(c, "login", "success", "", accountID)
	h.setSessionCookie(c, token, expires)
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) logout(c *echo.Context) error {
	if err := h.service.Logout(c.Request().Context(), sessionToken(c)); err != nil {
		return err
	}
	securitylog.Event(c, "logout", "success", "", 0)
	c.SetCookie(h.newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

// SessionBinding returns the token only after LoadUser has authenticated it.
func SessionBinding(c *echo.Context) string {
	if CurrentUser(c).ID == 0 {
		return ""
	}
	return sessionToken(c)
}

func sessionToken(c *echo.Context) string {
	cookie, err := c.Request().Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (h *Handler) newSessionCookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // The local demo uses HTTP.
		Name: sessionCookie, Value: token, Path: "/",
		MaxAge: maxAge, Secure: h.secureCookie, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
}

func (h *Handler) setSessionCookie(c *echo.Context, token string, expires time.Time) {
	c.Response().Header().Set("Cache-Control", "no-store")
	cookie := h.newSessionCookie(token, int(sessionTTL.Seconds())) //nolint:gosec // Secure follows the configured transport profile.
	cookie.Expires = expires
	c.SetCookie(cookie)
}
