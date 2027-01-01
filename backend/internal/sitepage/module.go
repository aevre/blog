// Package sitepage
package sitepage

import (
	"blog-server/internal/sitepage/handler"
	"blog-server/internal/sitepage/repository"
	"blog-server/internal/sitepage/service"

	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module(
		"sitepage",
		fx.Provide(
			repository.NewSitePageRepo,
			service.NewSitePageService,
			handler.NewSitePageHandler,
		),
	)
}
