// Package service
package service

import (
	"context"

	sitepagemodel "blog-server/internal/sitepage/model"
	"blog-server/internal/sitepage/repository"
)

type SitePageService interface {
	GetPage(ctx context.Context, slug string) (*sitepagemodel.Page, error)
	UpsertPage(ctx context.Context, slug string, page *sitepagemodel.Page) (*sitepagemodel.Page, error)
}

type sitepageService struct {
	repo repository.SitePageRepo
}

func NewSitePageService(repo repository.SitePageRepo) SitePageService {
	return &sitepageService{
		repo: repo,
	}
}

func (s *sitepageService) GetPage(ctx context.Context, slug string) (*sitepagemodel.Page, error) {
	return s.repo.GetBySlug(ctx, slug)
}

func (s *sitepageService) UpsertPage(ctx context.Context, slug string, page *sitepagemodel.Page) (*sitepagemodel.Page, error) {
	return s.repo.Upsert(ctx, slug, page)
}
