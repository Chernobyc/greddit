package webhttp

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/Chernobyc/greddit/internal/securitylog"
)

// Form checks a POST form contract and verifies its CSRF token before the handler.
func Form(fields ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if err := CheckForm(c, fields...); err != nil {
				return err
			}
			return next(c)
		}
	}
}

// CheckForm parses body-only fields and verifies the token before returning them.
func CheckForm(c *echo.Context, fields ...string) error {
	r := c.Request()
	values, err := parseBodyForm(r)
	if err != nil {
		return err
	}
	for name, values := range values {
		if len(values) != 1 || (name != csrfField && !slices.Contains(fields, name)) {
			return echo.ErrBadRequest
		}
	}
	state, _ := r.Context().Value(csrfContextKey{}).(*formSession)
	if !state.valid(values.Get(csrfField)) {
		securitylog.Event(c, "csrf", "denied", "invalid_form_token", 0)
		c.Response().Header().Set("Cache-Control", "no-store")
		return echo.NewHTTPError(http.StatusForbidden, "Form verification failed. Reload the page and try again.")
	}
	r.PostForm = values
	return nil
}

func parseBodyForm(r *http.Request) (url.Values, error) {
	if r.Header.Get("Content-Type") == "" && r.ContentLength == 0 {
		return nil, nil
	}
	types := r.Header.Values("Content-Type")
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || len(types) != 1 || mediaType != "application/x-www-form-urlencoded" {
		return nil, echo.NewHTTPError(http.StatusUnsupportedMediaType, "Expected URL-encoded form data.")
	}
	body, err := io.ReadAll(r.Body)
	if errors.Is(err, echo.ErrStatusRequestEntityTooLarge) {
		return nil, err
	}
	if err != nil {
		return nil, echo.ErrBadRequest
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, echo.ErrBadRequest
	}
	return values, nil
}

// PositiveID parses the decimal format used in routes and related form fields.
func PositiveID(value string, bits int) (int64, bool) {
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, false
		}
	}
	id, err := strconv.ParseInt(value, 10, bits)
	return id, err == nil && id > 0
}

// QueryFields decodes recognized query fields and ignores unrelated parameters.
func QueryFields(raw string, fields ...string) (url.Values, error) {
	result := make(url.Values)
	for pair := range strings.SplitSeq(raw, "&") {
		rawKey, rawValue, _ := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(rawKey)
		if err != nil || !slices.Contains(fields, key) {
			continue
		}
		value, err := url.QueryUnescape(rawValue)
		if err != nil || strings.Contains(pair, ";") || result.Has(key) {
			return nil, echo.ErrBadRequest
		}
		result.Set(key, value)
	}
	return result, nil
}
