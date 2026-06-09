package model

import "time"

type Product struct {
	ID            int64     `json:"id"`
	ShopID        int64     `json:"shop_id"`
	CategoryID    int64     `json:"category_id"`
	BrandID       int64     `json:"brand_id"`
	Name          string    `json:"name"`
	Subtitle      string    `json:"subtitle"`
	MainImage     string    `json:"main_image"`
	Images        string    `json:"images"`
	Detail        string    `json:"detail"`
	Price         float64   `json:"price"`
	OriginalPrice float64   `json:"original_price"`
	CostPrice     float64   `json:"cost_price"`
	SKU           string    `json:"sku"`
	Stock         int       `json:"stock"`
	Sold          int       `json:"sold"`
	Unit          string    `json:"unit"`
	Weight        float64   `json:"weight"`
	IsOnSale      int       `json:"is_on_sale"`
	IsNew         int       `json:"is_new"`
	IsHot         int       `json:"is_hot"`
	IsRecommend   int       `json:"is_recommend"`
	SortOrder     int       `json:"sort_order"`
	Status        int       `json:"status"`
	Specs         []ProductSpec `json:"specs,omitempty"`
	SKUs          []ProductSKU  `json:"skus,omitempty"`
	ShopName      string    `json:"shop_name,omitempty"`
	CategoryName  string    `json:"category_name,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ProductSpec struct {
	ID        int64    `json:"id"`
	ProductID int64    `json:"product_id"`
	Name      string   `json:"name"`
	Options   string   `json:"options"`
	SortOrder int      `json:"sort_order"`
}

type ProductSKU struct {
	ID           int64    `json:"id"`
	ProductID    int64    `json:"product_id"`
	SKU          string   `json:"sku"`
	SpecValues   string   `json:"spec_values"`
	Price        float64  `json:"price"`
	OriginalPrice float64 `json:"original_price"`
	Stock        int      `json:"stock"`
	Sold         int      `json:"sold"`
	Image        string   `json:"image"`
	Status       int      `json:"status"`
}

type ProductCreateRequest struct {
	ShopID        int64             `json:"shop_id" binding:"required"`
	CategoryID    int64             `json:"category_id" binding:"required"`
	BrandID       int64             `json:"brand_id"`
	Name          string            `json:"name" binding:"required"`
	Subtitle      string            `json:"subtitle"`
	MainImage     string            `json:"main_image"`
	Images        string            `json:"images"`
	Detail        string            `json:"detail"`
	Price         float64           `json:"price" binding:"required"`
	OriginalPrice float64           `json:"original_price"`
	CostPrice     float64           `json:"cost_price"`
	Stock         int               `json:"stock"`
	Unit          string            `json:"unit"`
	Weight        float64           `json:"weight"`
	Specs         []ProductSpecInput `json:"specs"`
	SKUs          []ProductSKUInput  `json:"skus"`
}

type ProductSpecInput struct {
	Name   string `json:"name"`
	Values   string `json:"options"`
}

type ProductSKUInput struct {
	SpecValues    string  `json:"spec_values"`
	Price         float64 `json:"price"`
	OriginalPrice float64 `json:"original_price"`
	Stock         int     `json:"stock"`
	Image         string  `json:"image"`
}

type ProductUpdateRequest struct {
	CategoryID    *int64   `json:"category_id"`
	BrandID       *int64   `json:"brand_id"`
	Name          string   `json:"name"`
	Subtitle      string   `json:"subtitle"`
	MainImage     string   `json:"main_image"`
	Images        string   `json:"images"`
	Detail        string   `json:"detail"`
	Price         *float64 `json:"price"`
	OriginalPrice *float64 `json:"original_price"`
	CostPrice     *float64 `json:"cost_price"`
	Stock         *int     `json:"stock"`
	Unit          string   `json:"unit"`
	Weight        *float64 `json:"weight"`
	IsOnSale      *int     `json:"is_on_sale"`
	IsNew         *int     `json:"is_new"`
	IsHot         *int     `json:"is_hot"`
	IsRecommend   *int     `json:"is_recommend"`
	SortOrder     *int     `json:"sort_order"`
	Status        *int     `json:"status"`
}

type ProductListRequest struct {
	Page       int    `form:"page" json:"page"`
	PerPage    int    `form:"per_page" json:"per_page"`
	CategoryID *int64 `form:"category_id" json:"category_id"`
	ShopID     *int64 `form:"shop_id" json:"shop_id"`
	BrandID    *int64 `form:"brand_id" json:"brand_id"`
	IsOnSale   *int   `form:"is_on_sale" json:"is_on_sale"`
	IsNew      *int   `form:"is_new" json:"is_new"`
	IsHot      *int   `form:"is_hot" json:"is_hot"`
	IsRecommend *int  `form:"is_recommend" json:"is_recommend"`
	Keyword    string `form:"keyword" json:"keyword"`
	MinPrice   *float64 `form:"min_price" json:"min_price"`
	MaxPrice   *float64 `form:"max_price" json:"max_price"`
	SortBy     string `form:"sort_by" json:"sort_by"`
	SortOrder  string `form:"sort_order" json:"sort_order"`
}
