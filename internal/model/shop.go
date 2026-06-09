package model

import "time"

type Shop struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	OwnerID     int64      `json:"owner_id"`
	Logo        string     `json:"logo"`
	Description string     `json:"description"`
	Notice      string     `json:"notice"`
	Status      int        `json:"status"`
	Level       int        `json:"level"`
	Rating      float64    `json:"rating"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ShopCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
	Notice      string `json:"notice"`
}

type ShopUpdateRequest struct {
	Name        string `json:"name"`
	Logo        string `json:"logo"`
	Description string `json:"description"`
	Notice      string `json:"notice"`
	Status      *int   `json:"status"`
}

type ShopListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  *int   `form:"status" json:"status"`
	Keyword string `form:"keyword" json:"keyword"`
}
