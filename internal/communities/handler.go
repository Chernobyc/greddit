package communities

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Chernobyc/greddit/internal/auth"
	"github.com/Chernobyc/greddit/internal/webhttp"
	"github.com/Chernobyc/greddit/web/views/pages"
)

// RegisterRoutes adds the community directory, creation form, and detail page.
func RegisterRoutes(e *echo.Echo, service *Service) {
	e.GET("/r/:slug", func(c *echo.Context) error {
		community, err := service.Get(c.Request().Context(), c.Param("slug"))
		if errors.Is(err, ErrNotFound) {
			return echo.ErrNotFound
		}
		if err != nil {
			return err
		}
		return webhttp.Render(c, http.StatusOK, pages.Community(auth.CurrentUser(c).Username, community.Slug, community.Description, community.Creator))
	})
	e.GET("/communities", func(c *echo.Context) error {
		communities, err := service.List(c.Request().Context())
		if err != nil {
			return err
		}
		items := make([]pages.CommunityLink, 0, len(communities))
		for _, community := range communities {
			items = append(items, pages.CommunityLink{Slug: community.Slug, Description: community.Description})
		}
		return webhttp.Render(c, http.StatusOK, pages.CommunityDirectory(auth.CurrentUser(c).Username, items))
	})
	e.GET("/communities/new", func(c *echo.Context) error {
		return webhttp.Render(c, http.StatusOK, pages.NewCommunity(auth.CurrentUser(c).Username, pages.CommunityForm{}))
	}, auth.RequireUser)
	e.POST("/communities", func(c *echo.Context) error {
		return createCommunity(c, service)
	}, auth.RequireUser, middleware.BodyLimit(16*1024))
}

func createCommunity(c *echo.Context, service *Service) error {
	r := c.Request()
	if err := r.ParseForm(); err != nil {
		return echo.ErrBadRequest
	}
	form := pages.CommunityForm{
		Slug: r.PostForm.Get("slug"), Description: r.PostForm.Get("description"),
	}
	user := auth.CurrentUser(c)
	err := service.Create(r.Context(), form.Slug, form.Description, user.ID)
	switch {
	case err == nil:
		return c.Redirect(http.StatusSeeOther, "/r/"+form.Slug)
	case errors.Is(err, errSlugFormat):
		form.SlugError = "Use 3 to 32 lowercase letters (a–z), digits, or underscores."
	case errors.Is(err, errSlugTaken):
		form.SlugError = "This community name is already taken."
	case errors.Is(err, errDescriptionLength):
		form.DescriptionError = "Enter a description of up to 1,000 characters."
	default:
		return err
	}
	return webhttp.Render(c, http.StatusUnprocessableEntity, pages.NewCommunity(user.Username, form))
}
