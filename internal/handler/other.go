package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/response"
)

type CouponHandler struct {
	couponService *service.CouponService
}

func NewCouponHandler(couponService *service.CouponService) *CouponHandler {
	return &CouponHandler{couponService: couponService}
}

func (h *CouponHandler) Create(c *gin.Context) {
	var req model.CouponCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	coupon, err := h.couponService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, coupon)
}

func (h *CouponHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的优惠券ID")
		return
	}

	coupon, err := h.couponService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if coupon == nil {
		response.NotFound(c, "优惠券不存在")
		return
	}
	response.Success(c, coupon)
}

func (h *CouponHandler) List(c *gin.Context) {
	var req model.CouponListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	coupons, total, err := h.couponService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, coupons, total, req.Page, req.PerPage)
}

func (h *CouponHandler) ListAvailable(c *gin.Context) {
	coupons, err := h.couponService.ListAvailable()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, coupons)
}

func (h *CouponHandler) Receive(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的优惠券ID")
		return
	}

	uc, err := h.couponService.Receive(userID, id)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, uc)
}

func (h *CouponHandler) ListUserCoupons(c *gin.Context) {
	userID := getUserID(c)
	status := -1
	if s := c.Query("status"); s != "" {
		status, _ = strconv.Atoi(s)
	}

	ucs, err := h.couponService.ListUserCoupons(userID, status)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, ucs)
}

type ReviewHandler struct {
	reviewService *service.ReviewService
}

func NewReviewHandler(reviewService *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewService: reviewService}
}

func (h *ReviewHandler) Create(c *gin.Context) {
	userID := getUserID(c)
	var req model.ReviewCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	review, err := h.reviewService.Create(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, review)
}

func (h *ReviewHandler) Reply(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的评价ID")
		return
	}

	var req model.ReviewReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.reviewService.Reply(id, req.Reply); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "回复成功", nil)
}

func (h *ReviewHandler) List(c *gin.Context) {
	var req model.ReviewListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	reviews, total, err := h.reviewService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, reviews, total, req.Page, req.PerPage)
}

type FavoriteHandler struct {
	favService *service.FavoriteService
}

func NewFavoriteHandler(favService *service.FavoriteService) *FavoriteHandler {
	return &FavoriteHandler{favService: favService}
}

func (h *FavoriteHandler) Add(c *gin.Context) {
	userID := getUserID(c)
	productID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	if err := h.favService.Add(userID, productID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "收藏成功", nil)
}

func (h *FavoriteHandler) Remove(c *gin.Context) {
	userID := getUserID(c)
	productID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	if err := h.favService.Remove(userID, productID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "取消收藏成功", nil)
}

func (h *FavoriteHandler) Check(c *gin.Context) {
	userID := getUserID(c)
	productID, err := strconv.ParseInt(c.Param("product_id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	isFav, err := h.favService.IsFavorite(userID, productID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, map[string]bool{"is_favorite": isFav})
}

func (h *FavoriteHandler) List(c *gin.Context) {
	userID := getUserID(c)
	page := parseInt(c.Query("page"), 1)
	perPage := parseInt(c.Query("per_page"), 20)

	favs, total, err := h.favService.List(userID, page, perPage)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, favs, total, page, perPage)
}

type BannerHandler struct {
	bannerService *service.BannerService
}

func NewBannerHandler(bannerService *service.BannerService) *BannerHandler {
	return &BannerHandler{bannerService: bannerService}
}

func (h *BannerHandler) Create(c *gin.Context) {
	var req model.BannerCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	banner, err := h.bannerService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, banner)
}

func (h *BannerHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的轮播图ID")
		return
	}

	banner, err := h.bannerService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if banner == nil {
		response.NotFound(c, "轮播图不存在")
		return
	}
	response.Success(c, banner)
}

func (h *BannerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的轮播图ID")
		return
	}

	var req model.BannerUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	banner, err := h.bannerService.Update(id, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, banner)
}

func (h *BannerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的轮播图ID")
		return
	}

	if err := h.bannerService.Delete(id); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *BannerHandler) ListActive(c *gin.Context) {
	banners, err := h.bannerService.ListActive()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, banners)
}

func (h *BannerHandler) List(c *gin.Context) {
	page := parseInt(c.Query("page"), 1)
	perPage := parseInt(c.Query("per_page"), 20)

	banners, total, err := h.bannerService.List(page, perPage)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, banners, total, page, perPage)
}

type RefundHandler struct {
	refundService *service.RefundService
}

func NewRefundHandler(refundService *service.RefundService) *RefundHandler {
	return &RefundHandler{refundService: refundService}
}

func (h *RefundHandler) Create(c *gin.Context) {
	userID := getUserID(c)
	var req model.RefundCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	refund, err := h.refundService.Create(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, refund)
}

func (h *RefundHandler) Process(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的退款ID")
		return
	}

	var req model.RefundProcessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.refundService.Process(id, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "处理成功", nil)
}

func (h *RefundHandler) List(c *gin.Context) {
	var req model.RefundListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	refunds, total, err := h.refundService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, refunds, total, req.Page, req.PerPage)
}

type NotificationHandler struct {
	notifService *service.NotificationService
}

func NewNotificationHandler(notifService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notifService: notifService}
}

func (h *NotificationHandler) List(c *gin.Context) {
	userID := getUserID(c)
	var req model.NotificationListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	notifs, total, err := h.notifService.ListByUser(userID, &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, notifs, total, req.Page, req.PerPage)
}

func (h *NotificationHandler) MarkRead(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的通知ID")
		return
	}

	if err := h.notifService.MarkRead(id, userID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "标记已读", nil)
}

func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	userID := getUserID(c)
	if err := h.notifService.MarkAllRead(userID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "全部标记已读", nil)
}

func (h *NotificationHandler) CountUnread(c *gin.Context) {
	userID := getUserID(c)
	count, err := h.notifService.CountUnread(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, map[string]int64{"unread_count": count})
}

type SearchHandler struct {
	searchService *service.SearchService
}

func NewSearchHandler(searchService *service.SearchService) *SearchHandler {
	return &SearchHandler{searchService: searchService}
}

func (h *SearchHandler) GetHistory(c *gin.Context) {
	userID := getUserID(c)
	limit := parseInt(c.Query("limit"), 10)

	history, err := h.searchService.GetHistory(userID, limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, history)
}

func (h *SearchHandler) ClearHistory(c *gin.Context) {
	userID := getUserID(c)
	if err := h.searchService.ClearHistory(userID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "清除成功", nil)
}

func (h *SearchHandler) GetHotKeywords(c *gin.Context) {
	limit := parseInt(c.Query("limit"), 10)
	keywords, err := h.searchService.GetHotKeywords(limit)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, keywords)
}

type PromotionHandler struct {
	promoService *service.PromotionService
}

func NewPromotionHandler(promoService *service.PromotionService) *PromotionHandler {
	return &PromotionHandler{promoService: promoService}
}

func (h *PromotionHandler) Create(c *gin.Context) {
	var req model.PromotionCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	promo, err := h.promoService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, promo)
}

func (h *PromotionHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的活动ID")
		return
	}

	promo, err := h.promoService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if promo == nil {
		response.NotFound(c, "活动不存在")
		return
	}
	response.Success(c, promo)
}

func (h *PromotionHandler) List(c *gin.Context) {
	var req model.PromotionListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	promos, total, err := h.promoService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, promos, total, req.Page, req.PerPage)
}

func (h *PromotionHandler) ListActive(c *gin.Context) {
	promos, err := h.promoService.ListActive()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, promos)
}

type DashboardHandler struct {
	dashboardService *service.DashboardService
}

func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetStats(c *gin.Context) {
	stats, err := h.dashboardService.GetStats()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, stats)
}
