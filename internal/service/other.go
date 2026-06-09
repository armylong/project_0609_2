package service

import (
	"database/sql"
	"errors"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
)

type CouponService struct {
	couponRepo *repository.CouponRepository
}

func NewCouponService(couponRepo *repository.CouponRepository) *CouponService {
	return &CouponService{couponRepo: couponRepo}
}

func (s *CouponService) Create(req *model.CouponCreateRequest) (*model.Coupon, error) {
	coupon := &model.Coupon{
		Name:        req.Name,
		Type:        req.Type,
		Value:       req.Value,
		MinAmount:   req.MinAmount,
		MaxDiscount: req.MaxDiscount,
		TotalCount:  req.TotalCount,
		PerLimit:    req.PerLimit,
		Scope:       req.Scope,
		ScopeValue:  req.ScopeValue,
		Status:      1,
	}
	if coupon.PerLimit <= 0 {
		coupon.PerLimit = 1
	}
	if err := s.couponRepo.Create(coupon); err != nil {
		return nil, err
	}
	return s.couponRepo.GetByID(coupon.ID)
}

func (s *CouponService) GetByID(id int64) (*model.Coupon, error) {
	return s.couponRepo.GetByID(id)
}

func (s *CouponService) List(req *model.CouponListRequest) ([]*model.Coupon, int64, error) {
	return s.couponRepo.List(req)
}

func (s *CouponService) ListAvailable() ([]*model.Coupon, error) {
	return s.couponRepo.ListAvailable()
}

func (s *CouponService) Receive(userID, couponID int64) (*model.UserCoupon, error) {
	coupon, err := s.couponRepo.GetByID(couponID)
	if err != nil {
		return nil, err
	}
	if coupon == nil || coupon.Status != 1 {
		return nil, errors.New("优惠券不存在或已失效")
	}
	if coupon.UsedCount >= coupon.TotalCount {
		return nil, errors.New("优惠券已被领完")
	}

	count, err := s.couponRepo.CountUserCoupon(userID, couponID)
	if err != nil {
		return nil, err
	}
	if count >= coupon.PerLimit {
		return nil, errors.New("已达到领取上限")
	}

	uc := &model.UserCoupon{
		UserID:   userID,
		CouponID: couponID,
		Status:   0,
	}
	if err := s.couponRepo.CreateUserCoupon(uc); err != nil {
		return nil, err
	}

	_ = s.couponRepo.IncrementUsed(couponID)

	return s.couponRepo.GetUserCoupon(userID, couponID)
}

func (s *CouponService) ListUserCoupons(userID int64, status int) ([]*model.UserCoupon, error) {
	return s.couponRepo.ListUserCoupons(userID, status)
}

type ReviewService struct {
	reviewRepo *repository.ReviewRepository
	userRepo   *repository.UserRepository
}

func NewReviewService(reviewRepo *repository.ReviewRepository, userRepo *repository.UserRepository) *ReviewService {
	return &ReviewService{reviewRepo: reviewRepo, userRepo: userRepo}
}

func (s *ReviewService) Create(userID int64, req *model.ReviewCreateRequest) (*model.ProductReview, error) {
	reviewed, err := s.reviewRepo.HasReviewed(userID, req.OrderID, req.ProductID)
	if err != nil {
		return nil, err
	}
	if reviewed {
		return nil, errors.New("您已评价过该商品")
	}

	review := &model.ProductReview{
		UserID:      userID,
		OrderID:     req.OrderID,
		ProductID:   req.ProductID,
		SKUID:       req.SKUID,
		Rating:      req.Rating,
		Content:     req.Content,
		Images:      req.Images,
		IsAnonymous: req.IsAnonymous,
		Status:      1,
	}
	if err := s.reviewRepo.Create(review); err != nil {
		return nil, err
	}
	return s.reviewRepo.GetByID(review.ID)
}

func (s *ReviewService) Reply(id int64, reply string) error {
	return s.reviewRepo.Reply(id, reply)
}

func (s *ReviewService) List(req *model.ReviewListRequest) ([]*model.ProductReview, int64, error) {
	return s.reviewRepo.List(req)
}

type FavoriteService struct {
	favRepo     *repository.FavoriteRepository
	productRepo *repository.ProductRepository
}

func NewFavoriteService(favRepo *repository.FavoriteRepository, productRepo *repository.ProductRepository) *FavoriteService {
	return &FavoriteService{favRepo: favRepo, productRepo: productRepo}
}

func (s *FavoriteService) Add(userID, productID int64) error {
	product, err := s.productRepo.GetByID(productID)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("商品不存在")
	}
	return s.favRepo.Add(userID, productID)
}

func (s *FavoriteService) Remove(userID, productID int64) error {
	return s.favRepo.Remove(userID, productID)
}

func (s *FavoriteService) IsFavorite(userID, productID int64) (bool, error) {
	return s.favRepo.IsFavorite(userID, productID)
}

func (s *FavoriteService) List(userID int64, page, perPage int) ([]*model.Favorite, int64, error) {
	return s.favRepo.List(userID, page, perPage)
}

type BannerService struct {
	bannerRepo *repository.BannerRepository
}

func NewBannerService(bannerRepo *repository.BannerRepository) *BannerService {
	return &BannerService{bannerRepo: bannerRepo}
}

func (s *BannerService) Create(req *model.BannerCreateRequest) (*model.Banner, error) {
	banner := &model.Banner{
		Title:     req.Title,
		Image:     req.Image,
		Link:      req.Link,
		LinkType:  req.LinkType,
		SortOrder: req.SortOrder,
		Status:    1,
	}
	if err := s.bannerRepo.Create(banner); err != nil {
		return nil, err
	}
	return s.bannerRepo.GetByID(banner.ID)
}

func (s *BannerService) GetByID(id int64) (*model.Banner, error) {
	return s.bannerRepo.GetByID(id)
}

func (s *BannerService) Update(id int64, req *model.BannerUpdateRequest) (*model.Banner, error) {
	banner, err := s.bannerRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if banner == nil {
		return nil, errors.New("轮播图不存在")
	}
	if req.Title != "" {
		banner.Title = req.Title
	}
	if req.Image != "" {
		banner.Image = req.Image
	}
	if req.Link != "" {
		banner.Link = req.Link
	}
	if req.LinkType != nil {
		banner.LinkType = *req.LinkType
	}
	if req.SortOrder != nil {
		banner.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		banner.Status = *req.Status
	}
	if err := s.bannerRepo.Update(banner); err != nil {
		return nil, err
	}
	return banner, nil
}

func (s *BannerService) Delete(id int64) error {
	return s.bannerRepo.Delete(id)
}

func (s *BannerService) ListActive() ([]*model.Banner, error) {
	return s.bannerRepo.ListActive()
}

func (s *BannerService) List(page, perPage int) ([]*model.Banner, int64, error) {
	return s.bannerRepo.List(page, perPage)
}

type RefundService struct {
	refundRepo *repository.RefundRepository
	orderRepo  *repository.OrderRepository
}

func NewRefundService(refundRepo *repository.RefundRepository, orderRepo *repository.OrderRepository) *RefundService {
	return &RefundService{refundRepo: refundRepo, orderRepo: orderRepo}
}

func (s *RefundService) Create(userID int64, req *model.RefundCreateRequest) (*model.RefundRequest, error) {
	order, err := s.orderRepo.GetByID(req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil || order.UserID != userID {
		return nil, errors.New("订单不存在")
	}
	if order.Status < model.OrderStatusPaid {
		return nil, errors.New("订单状态不允许退款")
	}

	refund := &model.RefundRequest{
		OrderID:     req.OrderID,
		UserID:      userID,
		Type:        req.Type,
		Reason:      req.Reason,
		Description: req.Description,
		Images:      req.Images,
		Amount:      order.PayAmount,
		Status:      0,
	}
	if err := s.refundRepo.Create(refund); err != nil {
		return nil, err
	}

	_ = s.orderRepo.UpdateStatus(req.OrderID, model.OrderStatusRefunding)
	return s.refundRepo.GetByID(refund.ID)
}

func (s *RefundService) Process(id int64, req *model.RefundProcessRequest) error {
	refund, err := s.refundRepo.GetByID(id)
	if err != nil {
		return err
	}
	if refund == nil {
		return errors.New("退款申请不存在")
	}
	if refund.Status != 0 {
		return errors.New("退款申请已处理")
	}

	if err := s.refundRepo.Process(id, req.Status, req.AdminRemark); err != nil {
		return err
	}

	if req.Status == 1 {
		_ = s.orderRepo.UpdateStatus(refund.OrderID, model.OrderStatusRefunded)
	} else if req.Status == 2 {
		_ = s.orderRepo.UpdateStatus(refund.OrderID, model.OrderStatusPaid)
	}
	return nil
}

func (s *RefundService) List(req *model.RefundListRequest) ([]*model.RefundRequest, int64, error) {
	return s.refundRepo.List(req)
}

type NotificationService struct {
	notifRepo *repository.NotificationRepository
}

func NewNotificationService(notifRepo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{notifRepo: notifRepo}
}

func (s *NotificationService) Create(userID int64, title, content, notifType string) error {
	notif := &model.Notification{
		UserID:  userID,
		Title:   title,
		Content: content,
		Type:    notifType,
		IsRead:  0,
	}
	return s.notifRepo.Create(notif)
}

func (s *NotificationService) ListByUser(userID int64, req *model.NotificationListRequest) ([]*model.Notification, int64, error) {
	return s.notifRepo.ListByUser(userID, req)
}

func (s *NotificationService) MarkRead(id, userID int64) error {
	return s.notifRepo.MarkRead(id, userID)
}

func (s *NotificationService) MarkAllRead(userID int64) error {
	return s.notifRepo.MarkAllRead(userID)
}

func (s *NotificationService) CountUnread(userID int64) (int64, error) {
	return s.notifRepo.CountUnread(userID)
}

type SearchService struct {
	searchRepo *repository.SearchHistoryRepository
}

func NewSearchService(searchRepo *repository.SearchHistoryRepository) *SearchService {
	return &SearchService{searchRepo: searchRepo}
}

func (s *SearchService) AddHistory(userID int64, keyword string) error {
	return s.searchRepo.Add(userID, keyword)
}

func (s *SearchService) GetHistory(userID int64, limit int) ([]*model.SearchHistory, error) {
	return s.searchRepo.ListByUser(userID, limit)
}

func (s *SearchService) ClearHistory(userID int64) error {
	return s.searchRepo.ClearByUser(userID)
}

func (s *SearchService) GetHotKeywords(limit int) ([]string, error) {
	return s.searchRepo.GetHotKeywords(limit)
}

type PromotionService struct {
	promoRepo *repository.PromotionRepository
}

func NewPromotionService(promoRepo *repository.PromotionRepository) *PromotionService {
	return &PromotionService{promoRepo: promoRepo}
}

func (s *PromotionService) Create(req *model.PromotionCreateRequest) (*model.Promotion, error) {
	p := &model.Promotion{
		Name:        req.Name,
		Type:        req.Type,
		Description: req.Description,
		Banner:      req.Banner,
		Rules:       req.Rules,
		Status:      1,
	}
	if err := s.promoRepo.Create(p); err != nil {
		return nil, err
	}
	return s.promoRepo.GetByID(p.ID)
}

func (s *PromotionService) GetByID(id int64) (*model.Promotion, error) {
	return s.promoRepo.GetByID(id)
}

func (s *PromotionService) List(req *model.PromotionListRequest) ([]*model.Promotion, int64, error) {
	return s.promoRepo.List(req)
}

func (s *PromotionService) ListActive() ([]*model.Promotion, error) {
	return s.promoRepo.ListActive()
}

type DashboardService struct {
	db         *sql.DB
	userRepo   *repository.UserRepository
	productRepo *repository.ProductRepository
	orderRepo  *repository.OrderRepository
	shopRepo   *repository.ShopRepository
	refundRepo *repository.RefundRepository
}

func NewDashboardService(db *sql.DB, userRepo *repository.UserRepository, productRepo *repository.ProductRepository, orderRepo *repository.OrderRepository, shopRepo *repository.ShopRepository, refundRepo *repository.RefundRepository) *DashboardService {
	return &DashboardService{db: db, userRepo: userRepo, productRepo: productRepo, orderRepo: orderRepo, shopRepo: shopRepo, refundRepo: refundRepo}
}

func (s *DashboardService) GetStats() (*model.DashboardStats, error) {
	stats := &model.DashboardStats{}

	var totalUsers int64
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers)
	stats.TotalUsers = totalUsers

	totalProducts, _ := s.productRepo.Count()
	stats.TotalProducts = totalProducts

	totalOrders, _ := s.orderRepo.CountTotal()
	stats.TotalOrders = totalOrders

	var totalShops int64
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM shops`).Scan(&totalShops)
	stats.TotalShops = totalShops

	todayOrders, todayAmount, _ := s.orderRepo.CountToday()
	stats.TodayOrders = todayOrders
	stats.TodayAmount = todayAmount

	monthOrders, monthAmount, _ := s.orderRepo.CountMonth()
	stats.MonthOrders = monthOrders
	stats.MonthAmount = monthAmount

	pendingRefunds, _ := s.refundRepo.CountPending()
	stats.PendingRefunds = pendingRefunds

	return stats, nil
}
