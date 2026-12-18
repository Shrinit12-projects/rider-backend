package models

import "time"

type BookmarkLabel string

const (
	BookmarkLabelHome     BookmarkLabel = "home"
	BookmarkLabelPG       BookmarkLabel = "pg"
	BookmarkLabelRentRoom BookmarkLabel = "rent_room"
	BookmarkLabelWork     BookmarkLabel = "work"
	BookmarkLabelOther    BookmarkLabel = "other"
)

type Bookmark struct {
	ID           string        `json:"id"`
	Label        BookmarkLabel `json:"label"`
	CustomLabel  *string       `json:"custom_label,omitempty"`
	BookmarkName string        `json:"bookmark_name"`
	FullAddress  string        `json:"full_address"`
	Latitude     float64       `json:"latitude"`
	Longitude    float64       `json:"longitude"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

type SaveBookmarkRequest struct {
	Label        BookmarkLabel `json:"label"`
	CustomLabel  *string       `json:"custom_label,omitempty"`
	BookmarkName string        `json:"bookmark_name"`
	FullAddress  string        `json:"full_address"`
	Latitude     float64       `json:"latitude"`
	Longitude    float64       `json:"longitude"`
}
