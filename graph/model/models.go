package model

import "time"

// Menu メニュー情報
type Menu struct {
	MenuID      string     `json:"menuId"`
	MenuName    string     `json:"menuName"`
	CategoryIDs []int      `json:"categoryIds"`
	GenreIDs    []int      `json:"genreIds"`
	CreatedAt   *time.Time `json:"createdAt,omitempty"`
	UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
}

// User ユーザー情報
type User struct {
	UserID    string     `json:"userId"`
	Auth0Sub  string     `json:"auth0Sub"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

// Favorite お気に入り情報
type Favorite struct {
	FavoriteID string     `json:"favoriteId"`
	MenuID     int        `json:"menuId"`
	UserID     int        `json:"userId"`
	CreatedAt  *time.Time `json:"createdAt,omitempty"`
}
