package auth

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/securitylog"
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
		securitylog.Event(c, "account_change", "denied", "invalid_credentials", 0)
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
	if err == nil {
		securitylog.Event(c, "logout_all", "success", "", 0)
	} else if errors.Is(err, errCredentials) {
		securitylog.Event(c, "logout_all", "denied", "invalid_session", 0)
	} else {
		return err
	}
	c.SetCookie(h.newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) changePassword(c *echo.Context) error {
	r := c.Request()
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
	securitylog.Event(c, "password_change", "success", "", 0)
	h.setSessionCookie(c, token, expires)
	return c.Redirect(http.StatusSeeOther, "/account")
}

func (h *Handler) rename(c *echo.Context) error {
	r := c.Request()
	release, err := h.passwordSlot(c)
	if err != nil {
		return err
	}
	defer release()
	if err := h.service.Rename(r.Context(), CurrentUser(c).ID, sessionToken(c),
		r.PostForm.Get("current_password"), r.PostForm.Get("username")); err != nil {
		return accountError(c, err)
	}
	securitylog.Event(c, "username_change", "success", "", 0)
	return c.Redirect(http.StatusSeeOther, "/account")
}

func (h *Handler) deleteAccount(c *echo.Context) error {
	r := c.Request()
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
	securitylog.Event(c, "account_delete", "success", "", 0)
	c.SetCookie(h.newSessionCookie("", -1))
	return c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handler) showRecovery(c *echo.Context) error {
	return webhttp.Render(c, http.StatusOK, pages.RecoverAccount(""))
}

func (h *Handler) recoverAccount(c *echo.Context) error {
	r := c.Request()
	username := r.PostForm.Get("username")
	releaseAttempt, err := reserveCredentialFailure(c, h.recoveryLimits, username)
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
	code, accountID, err := h.service.Recover(r.Context(), username, r.PostForm.Get("code"), r.PostForm.Get("new_password"))
	failedCredentials = errors.Is(err, errCredentials)
	switch {
	case err == nil:
		securitylog.Event(c, "account_recovery", "success", "", accountID)
		return showRecoveryCode(c, code)
	case errors.Is(err, errCredentials):
		securitylog.Event(c, "account_recovery", "denied", "invalid_credentials", 0)
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.RecoverAccount("Incorrect username or recovery code."))
	case errors.Is(err, errPasswordLength):
		return webhttp.Render(c, http.StatusUnprocessableEntity, pages.RecoverAccount("Use 15 to 128 characters for the new password."))
	default:
		securitylog.Event(c, "account_recovery", "error", "operation_failed", 0)
		return err
	}
}

func showRecoveryCode(c *echo.Context, code string) error {
	c.Response().Header().Set("Cache-Control", "no-store")
	return webhttp.Render(c, http.StatusOK, pages.RecoveryCode(code))
}
