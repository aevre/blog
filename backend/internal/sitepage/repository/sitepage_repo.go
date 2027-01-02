// Package repository persists and queries sitepage data.
package repository

import (
	"context"
	"fmt"

	"blog-server/ent"
	"blog-server/ent/sitepage"
	"blog-server/internal/platform/database"
	"blog-server/internal/shared/errx"
	sitepagemodel "blog-server/internal/sitepage/model"
)

type SitePageRepo interface {
	GetBySlug(ctx context.Context, slug string) (*sitepagemodel.Page, error)
	Upsert(ctx context.Context, slug string, page *sitepagemodel.Page) (*sitepagemodel.Page, error)
}

type sitepageRepo struct {
	ds *database.DataStore
}

func NewSitePageRepo(ds *database.DataStore) SitePageRepo {
	return &sitepageRepo{ds: ds}
}

func (r *sitepageRepo) GetBySlug(ctx context.Context, slug string) (*sitepagemodel.Page, error) {
	e, err := r.ds.Client(ctx).SitePage.
		Query().
		Where(sitepage.SlugEQ(slug)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return &sitepagemodel.Page{}, errx.New(errx.CodeNotFound, fmt.Errorf("page not found"))
		}
		return &sitepagemodel.Page{}, errx.New(errx.CodeInternalError, err)
	}
	return toDomainPage(e), nil
}

func (r *sitepageRepo) Upsert(ctx context.Context, slug string, page *sitepagemodel.Page) (*sitepagemodel.Page, error) {
	var result *sitepagemodel.Page
	err := r.ds.WithTx(ctx, func(ctx context.Context) error {
		existing, err := r.ds.Client(ctx).SitePage.
			Query().
			Where(sitepage.SlugEQ(slug)).
			ForUpdate().
			Only(ctx)
		if err != nil {
			if !ent.IsNotFound(err) {
				return errx.New(errx.CodeInternalError, err)
			}
			e, err := r.ds.Client(ctx).SitePage.
				Create().
				SetSlug(slug).
				SetTitle(page.Title).
				SetThemeJSON(page.Theme).
				SetBlocksJSON(page.Blocks).
				Save(ctx)
			if err != nil {
				return errx.New(errx.CodeInternalError, err)
			}

			result = toDomainPage(e)
			return nil
		}

		e, err := existing.
			Update().
			SetTitle(page.Title).
			SetThemeJSON(page.Theme).
			SetBlocksJSON(page.Blocks).
			Save(ctx)
		if err != nil {
			return errx.New(errx.CodeInternalError, err)
		}

		result = toDomainPage(e)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func toDomainPage(e *ent.SitePage) *sitepagemodel.Page {
	blocks := make([]sitepagemodel.ContentBlock, 0, len(e.BlocksJSON))

	for _, b := range e.BlocksJSON {
		blocks = append(blocks, sitepagemodel.ContentBlock{
			ID:      b.ID,
			Type:    b.Type,
			Visible: b.Visible,
			Props:   b.Props,
		})
	}

	return &sitepagemodel.Page{
		Slug:  e.Slug,
		Title: e.Title,
		Theme: sitepagemodel.ThemeConfig{
			Layout:      e.ThemeJSON.Layout,
			AccentColor: e.ThemeJSON.AccentColor,
		},
		Blocks:    blocks,
		UpdatedAt: e.UpdatedAt,
	}
}
