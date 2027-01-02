package handler

import (
	"blog-server/internal/platform/middleware"

	"github.com/labstack/echo/v5"
)

func RegisterSitePageRoutes(r *echo.Group, h SitePageHandler, auth *middleware.AuthMiddleware) {
	public := r.Group("/pages")

	public.GET("/:slug", h.GetPage)

	admin := r.Group("/admin/pages", auth.Handler())

	admin.PUT("/:slug", h.UpsertPage)
}
