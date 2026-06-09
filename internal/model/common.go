package model

import "time"

type Banner struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Image     string     `json:"image"`
	Link      string     `json:"link"`
	LinkType  int        `json:"link_type"`
	SortOrder int        `json:"sort_order"`
	Status    int        `json:"status"`
	StartTime *time.Time `json:"start_time,omitempty"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type BannerCreateRequest struct {
	Title     string `json:"title" binding:"required"`
	Image     string `json:"image" binding:"required"`
	Link      string `json:"link"`
	LinkType  int    `json:"link_type"`
	SortOrder int    `json:"sort_order"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type BannerUpdateRequest struct {
	Title     string `json:"title"`
	Image     string `json:"image"`
	Link      string `json:"link"`
	LinkType  *int   `json:"link_type"`
	SortOrder *int   `json:"sort_order"`
	Status    *int   `json:"status"`
}

type RefundRequest struct {
	ID          int64      `json:"id"`
	OrderID     int64      `json:"order_id"`
	UserID      int64      `json:"user_id"`
	Type        int        `json:"type"`
	Reason      string     `json:"reason"`
	Description string     `json:"description"`
	Images      string     `json:"images"`
	Amount      float64    `json:"amount"`
	Status      int        `json:"status"`
	AdminRemark string     `json:"admin_remark"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type RefundCreateRequest struct {
	OrderID     int64   `json:"order_id" binding:"required"`
	Type        int     `json:"type" binding:"required"`
	Reason      string  `json:"reason" binding:"required"`
	Description string  `json:"description"`
	Images      string  `json:"images"`
}

type RefundProcessRequest struct {
	Status      int    `json:"status" binding:"required"`
	AdminRemark string `json:"admin_remark"`
}

type RefundListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  *int   `form:"status" json:"status"`
	OrderID *int64 `form:"order_id" json:"order_id"`
	UserID  *int64 `form:"user_id" json:"user_id"`
}

type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	IsRead    int       `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

type NotificationListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Type    string `form:"type" json:"type"`
	IsRead  *int   `form:"is_read" json:"is_read"`
}

type DashboardStats struct {
	TotalUsers      int64   `json:"total_users"`
	TotalProducts   int64   `json:"total_products"`
	TotalOrders     int64   `json:"total_orders"`
	TotalShops      int64   `json:"total_shops"`
	TodayOrders     int64   `json:"today_orders"`
	TodayAmount     float64 `json:"today_amount"`
	MonthOrders     int64   `json:"month_orders"`
	MonthAmount     float64 `json:"month_amount"`
	PendingRefunds  int64   `json:"pending_refunds"`
}

type SearchHistory struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Keyword   string    `json:"keyword"`
	CreatedAt time.Time `json:"created_at"`
}
