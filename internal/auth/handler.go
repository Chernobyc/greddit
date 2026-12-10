package auth

import (
	"errors"
	"net/http"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/web/views/pages"
)

const (
	sessionCookie  = "greddit_session"
	userContextKey = "greddit.auth.user"
)

// Handler serves the account forms and manages the browser's session cookie.
type Handler struct {
	service *Service
}

// NewHandler connects the account forms to the account service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes adds the registration, login, and logout endpoints to Echo.
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	formLimit := middleware.BodyLimit(16 * 1024)
	e.GET("/register", h.showRegistration)
	e.POST("/register", h.register, formLimit)
	e.GET("/login", h.showLogin)
	e.POST("/login", h.login, formLimit)
	e.POST("/logout", h.logout, RequireUser)
}

// LoadUser resolves the session cookie and makes the account available to CurrentUser.
func (h *Handler) LoadUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		user, err := h.service.SessionUser(c.Request().Context(), sessionToken(c))
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Не удалось проверить сессию")
		}
		c.Set(userContextKey, user)
		return next(c)
	}
}

// CurrentUser returns the account loaded by LoadUser or the zero User for a guest.
func CurrentUser(c *echo.Context) User {
	user, _ := c.Get(userContextKey).(User)
	return user
}

// RequireUser redirects guests to the login page. Apply it after LoadUser.
func RequireUser(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if CurrentUser(c).Username == "" {
			return c.Redirect(http.StatusSeeOther, "/login")
		}
		return next(c)
	}
}

func (h *Handler) showRegistration(c *echo.Context) error {
	return render(c, http.StatusOK, pages.Register(pages.AuthForm{}))
}

func (h *Handler) register(c *echo.Context) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return echo.ErrBadRequest
	}
	form := pages.AuthForm{Username: r.PostForm.Get("username")}
	err := h.service.Register(r.Context(), form.Username, r.PostForm.Get("password"))
	switch {
	case err == nil:
		return c.Redirect(http.StatusSeeOther, "/login")
	case errors.Is(err, errUsernameFormat):
		form.UsernameError = "Введите от 3 до 32 строчных латинских букв, цифр или знаков подчёркивания."
	case errors.Is(err, errUsernameTaken):
		form.UsernameError = "Это имя пользователя уже занято."
	case errors.Is(err, errPasswordLength):
		form.PasswordError = "Пароль должен содержать не менее 8 символов и занимать не более 72 байт."
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "Не удалось зарегистрировать пользователя")
	}
	return render(c, http.StatusUnprocessableEntity, pages.Register(form))
}

func (h *Handler) showLogin(c *echo.Context) error {
	return render(c, http.StatusOK, pages.Login(pages.AuthForm{}))
}

func (h *Handler) login(c *echo.Context) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return echo.ErrBadRequest
	}
	form := pages.AuthForm{Username: r.PostForm.Get("username")}
	token, expires, err := h.service.Login(r.Context(), form.Username, r.PostForm.Get("password"), sessionToken(c))
	if errors.Is(err, errCredentials) {
		form.Error = "Неверное имя пользователя или пароль."
		return render(c, http.StatusUnprocessableEntity, pages.Login(form))
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Не удалось войти в аккаунт")
	}

	cookie := newSessionCookie(token, int(sessionTTL.Seconds()))
	cookie.Expires = expires
	c.SetCookie(cookie)
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) logout(c *echo.Context) error {
	if err := h.service.Logout(c.Request().Context(), sessionToken(c)); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Не удалось завершить сессию")
	}
	c.SetCookie(newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

func sessionToken(c *echo.Context) string {
	cookie, err := c.Request().Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func newSessionCookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/",
		MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
}

func render(c *echo.Context, status int, component templ.Component) error {
	c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Response().WriteHeader(status)
	return component.Render(c.Request().Context(), c.Response())
}
