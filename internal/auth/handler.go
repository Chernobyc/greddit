package auth

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

// Handler serves the registration form.
type Handler struct {
	service *Service
}

// NewHandler connects the account forms to the account service.
func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes adds the registration endpoints to Echo.
func (h *Handler) RegisterRoutes(e *echo.Echo) {
	formLimit := middleware.BodyLimit(16 * 1024)
	e.GET("/register", h.showRegistration)
	e.POST("/register", h.register, formLimit)
}
func (h *Handler) showRegistration(c *echo.Context) error {
	return webhttp.Render(c, http.StatusOK, pages.Register(pages.AuthForm{}))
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
		return c.Redirect(http.StatusSeeOther, "/")
	case errors.Is(err, errUsernameFormat):
		form.UsernameError = "Use 3 to 32 lowercase letters (a–z), digits, or underscores."
	case errors.Is(err, errUsernameTaken):
		form.UsernameError = "This username is already taken."
	case errors.Is(err, errPasswordLength):
		form.PasswordError = "The password must contain at least 8 characters and fit within 72 bytes."
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "Could not create the account")
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.Register(form))
}
