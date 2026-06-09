package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/config"
	"ecommerce-platform_zzl/internal/handler"
	"ecommerce-platform_zzl/internal/repository"
	"ecommerce-platform_zzl/internal/router"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/database"
)

func main() {
	cfgPath := "config.yaml"
	if len(os.Args) > 1 {
		cfgPath = os.Args[1]
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		cfg = config.Get()
	}

	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("创建数据目录失败: %v", err)
	}

	db, err := database.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()

	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("运行数据库迁移失败: %v", err)
	}

	repos := initRepos(db)
	services := initServices(cfg, db, repos)
	handlers := initHandlers(services)

	gin.SetMode(cfg.Server.Mode)
	engine := gin.Default()

	router.Setup(engine, services.Auth, handlers)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("电商平台服务启动于 %s", addr)
	if err := engine.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

type Repositories struct {
	User       *repository.UserRepository
	Category   *repository.CategoryRepository
	Brand      *repository.BrandRepository
	Shop       *repository.ShopRepository
	Product    *repository.ProductRepository
	Cart       *repository.CartRepository
	Order      *repository.OrderRepository
	Coupon     *repository.CouponRepository
	Review     *repository.ReviewRepository
	Favorite   *repository.FavoriteRepository
	Banner     *repository.BannerRepository
	Refund     *repository.RefundRepository
	Notification *repository.NotificationRepository
	SearchHistory *repository.SearchHistoryRepository
	Promotion  *repository.PromotionRepository
}

type Services struct {
	Auth        *service.AuthService
	User        *service.UserService
	Category    *service.CategoryService
	Brand       *service.BrandService
	Shop        *service.ShopService
	Product     *service.ProductService
	Cart        *service.CartService
	Order       *service.OrderService
	Coupon      *service.CouponService
	Review      *service.ReviewService
	Favorite    *service.FavoriteService
	Banner      *service.BannerService
	Refund      *service.RefundService
	Notification *service.NotificationService
	Search      *service.SearchService
	Promotion   *service.PromotionService
	Dashboard   *service.DashboardService
}

func initRepos(db *sql.DB) *Repositories {
	return &Repositories{
		User:       repository.NewUserRepository(db),
		Category:   repository.NewCategoryRepository(db),
		Brand:      repository.NewBrandRepository(db),
		Shop:       repository.NewShopRepository(db),
		Product:    repository.NewProductRepository(db),
		Cart:       repository.NewCartRepository(db),
		Order:      repository.NewOrderRepository(db),
		Coupon:     repository.NewCouponRepository(db),
		Review:     repository.NewReviewRepository(db),
		Favorite:   repository.NewFavoriteRepository(db),
		Banner:     repository.NewBannerRepository(db),
		Refund:     repository.NewRefundRepository(db),
		Notification: repository.NewNotificationRepository(db),
		SearchHistory: repository.NewSearchHistoryRepository(db),
		Promotion:  repository.NewPromotionRepository(db),
	}
}

func initServices(cfg *config.Config, db *sql.DB, repos *Repositories) *Services {
	authService := service.NewAuthService(repos.User, cfg)
	return &Services{
		Auth:        authService,
		User:        service.NewUserService(repos.User),
		Category:    service.NewCategoryService(repos.Category),
		Brand:       service.NewBrandService(repos.Brand),
		Shop:        service.NewShopService(repos.Shop),
		Product:     service.NewProductService(repos.Product, repos.Category, repos.Shop),
		Cart:        service.NewCartService(repos.Cart, repos.Product),
		Order:       service.NewOrderService(repos.Order, repos.Product, repos.Cart, repos.Coupon, repos.User),
		Coupon:      service.NewCouponService(repos.Coupon),
		Review:      service.NewReviewService(repos.Review, repos.User),
		Favorite:    service.NewFavoriteService(repos.Favorite, repos.Product),
		Banner:      service.NewBannerService(repos.Banner),
		Refund:      service.NewRefundService(repos.Refund, repos.Order),
		Notification: service.NewNotificationService(repos.Notification),
		Search:      service.NewSearchService(repos.SearchHistory),
		Promotion:   service.NewPromotionService(repos.Promotion),
		Dashboard:   service.NewDashboardService(db, repos.User, repos.Product, repos.Order, repos.Shop, repos.Refund),
	}
}

func initHandlers(services *Services) *router.Handlers {
	return &router.Handlers{
		Auth:        handler.NewAuthHandler(services.Auth),
		User:        handler.NewUserHandler(services.User),
		Category:    handler.NewCategoryHandler(services.Category),
		Brand:       handler.NewBrandHandler(services.Brand),
		Shop:        handler.NewShopHandler(services.Shop),
		Product:     handler.NewProductHandler(services.Product),
		Cart:        handler.NewCartHandler(services.Cart),
		Order:       handler.NewOrderHandler(services.Order),
		Coupon:      handler.NewCouponHandler(services.Coupon),
		Review:      handler.NewReviewHandler(services.Review),
		Favorite:    handler.NewFavoriteHandler(services.Favorite),
		Banner:      handler.NewBannerHandler(services.Banner),
		Refund:      handler.NewRefundHandler(services.Refund),
		Notification: handler.NewNotificationHandler(services.Notification),
		Search:      handler.NewSearchHandler(services.Search),
		Promotion:   handler.NewPromotionHandler(services.Promotion),
		Dashboard:   handler.NewDashboardHandler(services.Dashboard),
	}
}
