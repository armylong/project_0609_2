package model

import "time"

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	ParentID  int64     `json:"parent_id"`
	Level     int       `json:"level"`
	Icon      string    `json:"icon"`
	SortOrder int       `json:"sort_order"`
	IsNav     int       `json:"is_nav"`
	Status    int       `json:"status"`
	Children  []*Category `json:"children,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CategoryCreateRequest struct {
	Name      string `json:"name" binding:"required"`
	ParentID  int64  `json:"parent_id"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
	IsNav     int    `json:"is_nav"`
}

type CategoryUpdateRequest struct {
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	SortOrder *int   `json:"sort_order"`
	IsNav     *int   `json:"is_nav"`
	Status    *int   `json:"status"`
}

type Brand struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Logo        string    `json:"logo"`
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BrandCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type BrandUpdateRequest struct {
	Name        string `json:"name"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
	SortOrder   *int   `json:"sort_order"`
	Status      *int   `json:"status"`
}
