package router

import (
	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/handler"
	"ecommerce-platform_zzl/internal/middleware"
	"ecommerce-platform_zzl/internal/service"
)

func Setup(r *gin.Engine, authService *service.AuthService, handlers *Handlers) {
	r.Use(middleware.CORS())
	r.Use(middleware.RequestLogger())

	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", handlers.Auth.Register)
		api.POST("/auth/login", handlers.Auth.Login)

		auth := api.Group("").Use(middleware.Auth(authService))
		{
			auth.GET("/auth/profile", handlers.Auth.GetProfile)
			auth.PUT("/auth/profile", handlers.Auth.UpdateProfile)
			auth.PUT("/auth/password", handlers.Auth.ChangePassword)

			auth.GET("/users/addresses", handlers.User.ListAddresses)
			auth.POST("/users/addresses", handlers.User.CreateAddress)
			auth.PUT("/users/addresses/:id", handlers.User.UpdateAddress)
			auth.DELETE("/users/addresses/:id", handlers.User.DeleteAddress)

			auth.POST("/shops", handlers.Shop.Create)
			auth.GET("/shops/my", handlers.Shop.GetMyShop)
			auth.PUT("/shops/:id", handlers.Shop.Update)

			auth.POST("/cart/items", handlers.Cart.AddItem)
			auth.PUT("/cart/items/:id", handlers.Cart.UpdateItem)
			auth.DELETE("/cart/items/:id", handlers.Cart.DeleteItem)
			auth.PUT("/cart/check", handlers.Cart.CheckItems)
			auth.GET("/cart", handlers.Cart.GetSummary)
			auth.DELETE("/cart", handlers.Cart.Clear)

			auth.POST("/orders", handlers.Order.Create)
			auth.GET("/orders/my", handlers.Order.ListByUser)
			auth.GET("/orders/:id", handlers.Order.GetByID)
			auth.GET("/orders/no/:order_no", handlers.Order.GetByOrderNo)
			auth.PUT("/orders/:id/pay", handlers.Order.Pay)
			auth.PUT("/orders/:id/receive", handlers.Order.Receive)
			auth.PUT("/orders/:id/cancel", handlers.Order.Cancel)
			auth.GET("/orders/:id/logs", handlers.Order.GetLogs)

			auth.POST("/coupons/:id/receive", handlers.Coupon.Receive)
			auth.GET("/coupons/mine", handlers.Coupon.ListUserCoupons)

			auth.POST("/reviews", handlers.Review.Create)
			auth.POST("/favorites/:product_id", handlers.Favorite.Add)
			auth.DELETE("/favorites/:product_id", handlers.Favorite.Remove)
			auth.GET("/favorites/:product_id/check", handlers.Favorite.Check)
			auth.GET("/favorites", handlers.Favorite.List)

			auth.GET("/notifications", handlers.Notification.List)
			auth.PUT("/notifications/:id/read", handlers.Notification.MarkRead)
			auth.PUT("/notifications/read-all", handlers.Notification.MarkAllRead)
			auth.GET("/notifications/unread-count", handlers.Notification.CountUnread)

			auth.GET("/search/history", handlers.Search.GetHistory)
			auth.DELETE("/search/history", handlers.Search.ClearHistory)
		}

		api.GET("/shops", handlers.Shop.List)
		api.GET("/shops/:id", handlers.Shop.GetByID)

		api.GET("/products", handlers.Product.List)
		api.GET("/products/:id", handlers.Product.GetByID)

		api.GET("/categories", handlers.Category.List)
		api.GET("/categories/tree", handlers.Category.GetTree)
		api.GET("/categories/:id", handlers.Category.GetByID)

		api.GET("/brands", handlers.Brand.List)
		api.GET("/brands/all", handlers.Brand.GetAll)
		api.GET("/brands/:id", handlers.Brand.GetByID)

		api.GET("/coupons/available", handlers.Coupon.ListAvailable)
		api.GET("/coupons", handlers.Coupon.List)

		api.GET("/reviews", handlers.Review.List)

		api.GET("/banners/active", handlers.Banner.ListActive)
		api.GET("/banners", handlers.Banner.List)

		api.GET("/promotions/active", handlers.Promotion.ListActive)
		api.GET("/promotions", handlers.Promotion.List)

		api.GET("/search/hot", handlers.Search.GetHotKeywords)

		api.GET("/dashboard/stats", handlers.Dashboard.GetStats)

		admin := api.Group("/admin").Use(middleware.Auth(authService), middleware.AdminOnly())
		{
			admin.GET("/users", handlers.User.List)
			admin.PUT("/users/:id/status", handlers.User.UpdateStatus)
			admin.GET("/users/:id", handlers.User.GetByID)

			admin.POST("/categories", handlers.Category.Create)
			admin.PUT("/categories/:id", handlers.Category.Update)
			admin.DELETE("/categories/:id", handlers.Category.Delete)

			admin.POST("/brands", handlers.Brand.Create)
			admin.PUT("/brands/:id", handlers.Brand.Update)
			admin.DELETE("/brands/:id", handlers.Brand.Delete)

			admin.POST("/products", handlers.Product.Create)
			admin.PUT("/products/:id", handlers.Product.Update)
			admin.DELETE("/products/:id", handlers.Product.Delete)

			admin.PUT("/orders/:id/ship", handlers.Order.Ship)
			admin.GET("/orders", handlers.Order.List)

			admin.POST("/coupons", handlers.Coupon.Create)
			admin.GET("/coupons/:id", handlers.Coupon.GetByID)

			admin.PUT("/reviews/:id/reply", handlers.Review.Reply)

			admin.POST("/banners", handlers.Banner.Create)
			admin.PUT("/banners/:id", handlers.Banner.Update)
			admin.DELETE("/banners/:id", handlers.Banner.Delete)
			admin.GET("/banners/:id", handlers.Banner.GetByID)

			admin.POST("/refunds/:id/process", handlers.Refund.Process)
			admin.GET("/refunds", handlers.Refund.List)

			admin.POST("/promotions", handlers.Promotion.Create)
			admin.GET("/promotions/:id", handlers.Promotion.GetByID)
		}
	}
}

type Handlers struct {
	Auth        *handler.AuthHandler
	User        *handler.UserHandler
	Category    *handler.CategoryHandler
	Brand       *handler.BrandHandler
	Shop        *handler.ShopHandler
	Product     *handler.ProductHandler
	Cart        *handler.CartHandler
	Order       *handler.OrderHandler
	Coupon      *handler.CouponHandler
	Review      *handler.ReviewHandler
	Favorite    *handler.FavoriteHandler
	Banner      *handler.BannerHandler
	Refund      *handler.RefundHandler
	Notification *handler.NotificationHandler
	Search      *handler.SearchHandler
	Promotion   *handler.PromotionHandler
	Dashboard   *handler.DashboardHandler
}
