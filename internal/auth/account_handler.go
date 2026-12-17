package auth

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

func (h *Handler) showAccount(c *echo.Context) error {
	return renderAccount(c, http.StatusOK, "")
}

func renderAccount(c *echo.Context, status int, message string) error {
	c.Response().Header().Set("Cache-Control", "no-store")
	return webhttp.Render(c, status, pages.AccountSettings(CurrentUser(c).Username, message))
}

func accountError(c *echo.Context, err error) error {
	switch {
	case errors.Is(err, errCredentials):
		return renderAccount(c, http.StatusUnprocessableEntity, "The current password or session is invalid.")
	case errors.Is(err, errPasswordLength):
		return renderAccount(c, http.StatusUnprocessableEntity, "Use 15 to 128 characters for the new password.")
	case errors.Is(err, errUsernameFormat):
		return renderAccount(c, http.StatusUnprocessableEntity, "Use 3 to 32 lowercase letters (a–z), digits, or underscores.")
	case errors.Is(err, errUsernameTaken):
		return renderAccount(c, http.StatusUnprocessableEntity, "This username is unavailable.")
	default:
		return err
	}
}

func (h *Handler) logoutAll(c *echo.Context) error {
	err := h.service.LogoutAll(c.Request().Context(), CurrentUser(c).ID, sessionToken(c))
	if err != nil && !errors.Is(err, errCredentials) {
		return err
	}
	c.SetCookie(h.newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) changePassword(c *echo.Context) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return formError(err)
	}
	release, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer release()
	token, expires, err := h.service.ChangePassword(r.Context(), CurrentUser(c).ID, sessionToken(c),
		r.PostForm.Get("current_password"), r.PostForm.Get("new_password"))
	if err != nil {
		return accountError(c, err)
	}
	h.setSessionCookie(c, token, expires)
	return c.Redirect(http.StatusSeeOther, "/account")
}

func (h *Handler) rename(c *echo.Context) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return formError(err)
	}
	release, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer release()
	if err := h.service.Rename(r.Context(), CurrentUser(c).ID, sessionToken(c),
		r.PostForm.Get("current_password"), r.PostForm.Get("username")); err != nil {
		return accountError(c, err)
	}
	return c.Redirect(http.StatusSeeOther, "/account")
}

func (h *Handler) deleteAccount(c *echo.Context) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return formError(err)
	}
	if r.PostForm.Get("confirm") != "yes" {
		return renderAccount(c, http.StatusUnprocessableEntity, "Confirm that you want to delete your account.")
	}
	release, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer release()
	if err := h.service.Delete(r.Context(), CurrentUser(c).ID, sessionToken(c), r.PostForm.Get("current_password")); err != nil {
		return accountError(c, err)
	}
	c.SetCookie(h.newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) showRecovery(c *echo.Context) error {
	return webhttp.Render(c, http.StatusOK, pages.RecoverAccount(""))
}

func (h *Handler) recoverAccount(c *echo.Context) error {
	r := c.Request()
	parseErr := r.ParseForm()
	username := r.PostForm.Get("username")
	releaseAttempt, err := h.reserveCredentials(c, h.recoveryLimits, username, parseErr)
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
	code, err := h.service.Recover(r.Context(), username, r.PostForm.Get("code"), r.PostForm.Get("new_password"))
	failedCredentials = errors.Is(err, errCredentials)
	switch {
	case err == nil:
		return showRecoveryCode(c, code)
	case errors.Is(err, errCredentials):
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.RecoverAccount("Incorrect username or recovery code."))
	case errors.Is(err, errPasswordLength):
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.RecoverAccount("Use 15 to 128 characters for the new password."))
	default:
		return err
	}
}

func showRecoveryCode(c *echo.Context, code string) error {
	c.Response().Header().Set("Cache-Control", "no-store")
	return webhttp.Render(c, http.StatusOK, pages.RecoveryCode(code))
}
