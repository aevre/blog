package handler

import (
	"blog-server/internal/shared/httpx"
	"blog-server/internal/sitepage/service"

	"github.com/labstack/echo/v5"
)

type SitePageHandler interface {
	GetPage(c *echo.Context) error
	UpsertPage(c *echo.Context) error
}

type sitepageHandler struct {
	svc service.SitePageService
}

func NewSitePageHandler(svc service.SitePageService) SitePageHandler {
	return &sitepageHandler{
		svc: svc,
	}
}

func (h *sitepageHandler) GetPage(c *echo.Context) error {
	slug := c.Param("slug")

	page, err := h.svc.GetPage(c.Request().Context(), slug)
	if err != nil {
		return err
	}

	return httpx.OK(c, httpx.Success(page))
}

func (h *sitepageHandler) UpsertPage(c *echo.Context) error {
	panic("unimplemented")
}
