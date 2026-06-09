package model

import "time"

type CartItem struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	ProductID int64     `json:"product_id"`
	SKUID     int64     `json:"sku_id"`
	Quantity  int       `json:"quantity"`
	IsChecked int       `json:"is_checked"`
	Product   *Product  `json:"product,omitempty"`
	SKUInfo   *ProductSKU `json:"sku_info,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CartAddRequest struct {
	ProductID int64 `json:"product_id" binding:"required"`
	SKUID     int64 `json:"sku_id"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}

type CartUpdateRequest struct {
	Quantity  *int `json:"quantity"`
	IsChecked *int `json:"is_checked"`
}

type CartCheckRequest struct {
	ItemIDs []int64 `json:"item_ids" binding:"required"`
	Checked int     `json:"checked"`
}

type CartSummary struct {
	TotalCount    int     `json:"total_count"`
	TotalAmount   float64 `json:"total_amount"`
	CheckedCount  int     `json:"checked_count"`
	CheckedAmount float64 `json:"checked_amount"`
	Items         []*CartItem `json:"items"`
}
