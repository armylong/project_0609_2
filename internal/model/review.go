package model

import "time"

type ProductReview struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	OrderID     int64      `json:"order_id"`
	ProductID   int64      `json:"product_id"`
	SKUID       int64      `json:"sku_id"`
	Rating      int        `json:"rating"`
	Content     string     `json:"content"`
	Images      string     `json:"images"`
	IsAnonymous int        `json:"is_anonymous"`
	Reply       string     `json:"reply"`
	RepliedAt   *time.Time `json:"replied_at,omitempty"`
	Status      int        `json:"status"`
	User        *User      `json:"user,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ReviewCreateRequest struct {
	OrderID     int64   `json:"order_id" binding:"required"`
	ProductID   int64   `json:"product_id" binding:"required"`
	SKUID       int64   `json:"sku_id"`
	Rating      int     `json:"rating" binding:"required,min=1,max=5"`
	Content     string  `json:"content"`
	Images      string  `json:"images"`
	IsAnonymous int     `json:"is_anonymous"`
}

type ReviewReplyRequest struct {
	Reply string `json:"reply" binding:"required"`
}

type ReviewListRequest struct {
	Page      int    `form:"page" json:"page"`
	PerPage   int    `form:"per_page" json:"per_page"`
	ProductID *int64 `form:"product_id" json:"product_id"`
	UserID    *int64 `form:"user_id" json:"user_id"`
	Rating    *int   `form:"rating" json:"rating"`
	Status    *int   `form:"status" json:"status"`
}

type Favorite struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ProductID int64     `json:"product_id"`
	Product   *Product  `json:"product,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type FavoriteListRequest struct {
	Page    int `form:"page" json:"page"`
	PerPage int `form:"per_page" json:"per_page"`
}
