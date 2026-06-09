package model

import "time"

const (
	CouponTypeFixed    = 1
	CouponTypePercent  = 2
	CouponScopeAll     = 0
	CouponScopeCategory = 1
	CouponScopeProduct  = 2
)

type Coupon struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Type        int        `json:"type"`
	Value       float64    `json:"value"`
	MinAmount   float64    `json:"min_amount"`
	MaxDiscount float64    `json:"max_discount"`
	TotalCount  int        `json:"total_count"`
	UsedCount   int        `json:"used_count"`
	PerLimit    int        `json:"per_limit"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time"`
	Scope       int        `json:"scope"`
	ScopeValue  string     `json:"scope_value"`
	Status      int        `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type UserCoupon struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	CouponID  int64      `json:"coupon_id"`
	OrderID   int64      `json:"order_id"`
	Status    int        `json:"status"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	Coupon    *Coupon    `json:"coupon,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type CouponCreateRequest struct {
	Name        string  `json:"name" binding:"required"`
	Type        int     `json:"type" binding:"required"`
	Value       float64 `json:"value" binding:"required"`
	MinAmount   float64 `json:"min_amount"`
	MaxDiscount float64 `json:"max_discount"`
	TotalCount  int     `json:"total_count" binding:"required"`
	PerLimit    int     `json:"per_limit"`
	StartTime   string  `json:"start_time" binding:"required"`
	EndTime     string  `json:"end_time" binding:"required"`
	Scope       int     `json:"scope"`
	ScopeValue  string  `json:"scope_value"`
}

type CouponListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  *int   `form:"status" json:"status"`
	Type    *int   `form:"type" json:"type"`
}

type Promotion struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Type        int       `json:"type"`
	Description string    `json:"description"`
	Banner      string    `json:"banner"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Rules       string    `json:"rules"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PromotionCreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Type        int    `json:"type" binding:"required"`
	Description string `json:"description"`
	Banner      string `json:"banner"`
	StartTime   string `json:"start_time" binding:"required"`
	EndTime     string `json:"end_time" binding:"required"`
	Rules       string `json:"rules"`
}

type PromotionListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  *int   `form:"status" json:"status"`
	Type    *int   `form:"type" json:"type"`
}
