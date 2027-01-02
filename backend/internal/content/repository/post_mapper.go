// Package repository persists and maps content data.
package repository

import (
	"blog-server/ent"
	contentmodel "blog-server/internal/content/model"
)

func extractAuthor(p *ent.Post) string {
	if p.Edges.Author == nil {
		return ""
	}
	return p.Edges.Author.Username
}

// toPost converts an ent.Post to contentmodel.Post.
func toPost(p *ent.Post) *contentmodel.Post {
	if p == nil {
		return &contentmodel.Post{}
	}

	return &contentmodel.Post{
		ID:      p.ID,
		Title:   p.Title,
		Summary: p.Summary,
		Cover:   p.Cover,

		User:   extractAuthor(p),
		UserID: p.UserID,

		Content:         p.Content,
		ReadTimeMinutes: p.ReadTimeMinutes,
		ViewCount:       p.ViewCount,

		Status: p.Status,

		PublishedAt: p.PublishedAt,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,

		Tags:       toPostTags(p.Edges.Tags),
		Categories: toPostCategories(p.Edges.Categories),
	}
}

func toPosts(ps []*ent.Post) []*contentmodel.Post {
	if len(ps) == 0 {
		return nil
	}

	res := make([]*contentmodel.Post, len(ps))
	for i, p := range ps {
		res[i] = toPost(p)
	}

	return res
}
