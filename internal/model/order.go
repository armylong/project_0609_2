package model

import "time"

const (
	OrderStatusPending   = 0
	OrderStatusPaid      = 1
	OrderStatusShipped   = 2
	OrderStatusReceived  = 3
	OrderStatusCompleted = 4
	OrderStatusCancelled = 5
	OrderStatusRefunding = 6
	OrderStatusRefunded  = 7
)

type Order struct {
	ID               int64      `json:"id"`
	OrderNo          string     `json:"order_no"`
	UserID           int64      `json:"user_id"`
	ShopID           int64      `json:"shop_id"`
	TotalAmount      float64    `json:"total_amount"`
	PayAmount        float64    `json:"pay_amount"`
	FreightAmount    float64    `json:"freight_amount"`
	DiscountAmount   float64    `json:"discount_amount"`
	PaymentMethod    string     `json:"payment_method"`
	PaymentNo        string     `json:"payment_no"`
	PaymentAt        *time.Time `json:"payment_at,omitempty"`
	ShippingName     string     `json:"shipping_name"`
	ShippingPhone    string     `json:"shipping_phone"`
	ShippingProvince string     `json:"shipping_province"`
	ShippingCity     string     `json:"shipping_city"`
	ShippingDistrict string     `json:"shipping_district"`
	ShippingAddress  string     `json:"shipping_address"`
	ShippingNo       string     `json:"shipping_no"`
	ShippingCompany  string     `json:"shipping_company"`
	ShippedAt        *time.Time `json:"shipped_at,omitempty"`
	ReceivedAt       *time.Time `json:"received_at,omitempty"`
	Status           int        `json:"status"`
	BuyerMessage     string     `json:"buyer_message"`
	SellerMessage    string     `json:"seller_message"`
	CancelReason     string     `json:"cancel_reason"`
	AutoConfirmDays  int        `json:"auto_confirm_days"`
	Items            []*OrderItem `json:"items,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type OrderItem struct {
	ID          int64   `json:"id"`
	OrderID     int64   `json:"order_id"`
	ProductID   int64   `json:"product_id"`
	SKUID       int64   `json:"sku_id"`
	ProductName string  `json:"product_name"`
	SKUDesc     string  `json:"sku_desc"`
	Image       string  `json:"image"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
	TotalAmount float64 `json:"total_amount"`
}

type OrderLog struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	Operator  string    `json:"operator"`
	Action    string    `json:"action"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type OrderCreateRequest struct {
	AddressID      int64   `json:"address_id" binding:"required"`
	CouponID       int64   `json:"coupon_id"`
	BuyerMessage   string  `json:"buyer_message"`
	Items          []OrderItemInput `json:"items" binding:"required,min=1"`
}

type OrderItemInput struct {
	ProductID int64 `json:"product_id" binding:"required"`
	SKUID     int64 `json:"sku_id"`
	Quantity  int   `json:"quantity" binding:"required,min=1"`
}

type OrderPayRequest struct {
	PaymentMethod string `json:"payment_method" binding:"required"`
}

type OrderShipRequest struct {
	ShippingNo      string `json:"shipping_no" binding:"required"`
	ShippingCompany string `json:"shipping_company" binding:"required"`
}

type OrderCancelRequest struct {
	Reason string `json:"reason"`
}

type OrderListRequest struct {
	Page    int    `form:"page" json:"page"`
	PerPage int    `form:"per_page" json:"per_page"`
	Status  *int   `form:"status" json:"status"`
	OrderNo string `form:"order_no" json:"order_no"`
	StartAt string `form:"start_at" json:"start_at"`
	EndAt   string `form:"end_at" json:"end_at"`
}
