package schema

import (
	sitepagemodel "blog-server/internal/sitepage/model"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// SitePage holds the schema definition for the SitePage entity.
type SitePage struct {
	ent.Schema
}

func (SitePage) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}

// Fields of the SitePage.
func (SitePage) Fields() []ent.Field {
	return []ent.Field{
		field.String("slug").
			Unique().
			Immutable().
			MaxLen(64).
			StorageKey("slug"),
		field.String("title").
			NotEmpty().
			MaxLen(120),
		field.JSON("theme_json", sitepagemodel.ThemeConfig{}).
			Default(sitepagemodel.ThemeConfig{Layout: "split", AccentColor: "#2563eb"}).
			StorageKey("theme_json"),
		field.JSON("blocks_json", []sitepagemodel.ContentBlock{}).
			Default([]sitepagemodel.ContentBlock{}).
			StorageKey("blocks_json"),
	}
}

// Edges of the SitePage.
func (SitePage) Edges() []ent.Edge {
	return nil
}
