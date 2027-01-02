// Package repository persists and maps account data.
package repository

import (
	"blog-server/ent"
	accountmodel "blog-server/internal/account/model"
)

func toUser(u *ent.User) *accountmodel.User {
	if u == nil {
		return &accountmodel.User{}
	}

	return &accountmodel.User{
		ID:        u.ID,
		UUID:      u.UUID,
		Username:  u.Username,
		Email:     u.Email,
		Avatar:    u.Avatar,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
