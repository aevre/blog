// Package handler exposes sitepage HTTP endpoints.
package handler

import (
	"errors"
	"strings"
	"unicode/utf8"

	accountmodel "blog-server/internal/account/model"
	"blog-server/internal/authz"
	"blog-server/internal/shared/contextx"
	"blog-server/internal/shared/errx"
	"blog-server/internal/shared/httpx"
	sitepagemodel "blog-server/internal/sitepage/model"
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

type upsertPageRequest struct {
	Title  *string                       `json:"title"`
	Theme  *themeRequest                 `json:"theme"`
	Blocks *[]sitepagemodel.ContentBlock `json:"blocks"`
}

type themeRequest struct {
	Layout      *string `json:"layout"`
	AccentColor *string `json:"accent_color"`
}

func (r *upsertPageRequest) Validate() error {
	if r.Title == nil || r.Theme == nil || r.Blocks == nil {
		return errors.New("title, theme, and blocks are required")
	}
	*r.Title = strings.TrimSpace(*r.Title)
	if utf8.RuneCountInString(*r.Title) == 0 || utf8.RuneCountInString(*r.Title) > 120 {
		return errors.New("title must contain 1 to 120 characters")
	}
	if r.Theme.Layout == nil || r.Theme.AccentColor == nil {
		return errors.New("theme layout and accent_color are required")
	}
	if !sitepagemodel.AllowedLayoutType[*r.Theme.Layout] {
		return errors.New("unsupported theme layout")
	}
	if *r.Theme.AccentColor != "" && !sitepagemodel.ValidAccentColor(*r.Theme.AccentColor) {
		return errors.New("invalid theme accent color")
	}
	seen := make(map[string]struct{}, len(*r.Blocks))
	for _, block := range *r.Blocks {
		if block.ID == "" {
			return errors.New("block id is required")
		}
		if _, ok := seen[block.ID]; ok {
			return errors.New("block ids must be unique")
		}
		seen[block.ID] = struct{}{}
		if !sitepagemodel.AllowedBlockType[block.Type] {
			return errors.New("unsupported block type")
		}
	}
	return nil
}

func (h *sitepageHandler) UpsertPage(c *echo.Context) error {
	actor, ok := contextx.GetUser(c.Request().Context())
	if !ok || actor.ID == 0 {
		return errx.New(errx.CodeUnauthorized, errors.New("authentication required"))
	}
	if actor.Role != accountmodel.UserRoleAdmin {
		return authz.ErrForbidden()
	}

	req := new(upsertPageRequest)
	if err := c.Bind(req); err != nil {
		return errx.New(errx.CodeInvalidParam, err)
	}
	if err := req.Validate(); err != nil {
		return errx.New(errx.CodeInvalidParam, err)
	}

	page, err := h.svc.UpsertPage(c.Request().Context(), c.Param("slug"), &sitepagemodel.Page{
		Title:  *req.Title,
		Theme:  sitepagemodel.ThemeConfig{Layout: *req.Theme.Layout, AccentColor: *req.Theme.AccentColor},
		Blocks: *req.Blocks,
	})
	if err != nil {
		return err
	}
	return httpx.OK(c, httpx.Success(page))
}
