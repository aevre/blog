package repository

import (
	"blog-server/ent"
	contentmodel "blog-server/internal/content/model"
)

// toPostTag converts an ent.PostTag to contentmodel.PostTag
func toPostTag(t *ent.PostTag) contentmodel.PostTag {
	if t == nil {
		return contentmodel.PostTag{}
	}
	return contentmodel.PostTag{
		ID:        t.ID,
		Name:      t.Name,
		Slug:      t.Slug,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

// toPostTags converts ent.PostTags to contentmodel.PostTags.
func toPostTags(tags []*ent.PostTag) []contentmodel.PostTag {
	if len(tags) == 0 {
		return nil
	}

	res := make([]contentmodel.PostTag, len(tags))

	for i, t := range tags {
		res[i] = toPostTag(t)
	}

	return res
}
