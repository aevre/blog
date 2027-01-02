// Package sitepagemodel defines sitepage domain data.
package sitepagemodel

import (
	"regexp"
	"time"
)

var hexColorRe = regexp.MustCompile(
	`^(transparent|#([0-9a-fA-F]{3}|[0-9a-fA-F]{4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})|rgba?\(\s*[\d.\s,%]+\s*\)|hsla?\(\s*[\d.\s,%]+\s*\))$`,
)

// ValidAccentColor reports whether a non-empty accent color matches supported CSS formats.
func ValidAccentColor(value string) bool { return hexColorRe.MatchString(value) }

var AllowedBlockType = map[string]bool{
	"hero":     true,
	"markdown": true,
}

var AllowedLayoutType = map[string]bool{
	"split":     true,
	"single":    true,
	"editorial": true,
}

type ThemeConfig struct {
	Layout      string `json:"layout"`
	AccentColor string `json:"accent_color"`
}

type ContentBlock struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Visible bool           `json:"visible"`
	Props   map[string]any `json:"props"`
}

type Page struct {
	Slug      string         `json:"slug"`
	Title     string         `json:"title"`
	Theme     ThemeConfig    `json:"theme"`
	Blocks    []ContentBlock `json:"blocks"`
	UpdatedAt time.Time      `json:"updated_at"`
}
