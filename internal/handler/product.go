package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/response"
)

type ShopHandler struct {
	shopService *service.ShopService
}

func NewShopHandler(shopService *service.ShopService) *ShopHandler {
	return &ShopHandler{shopService: shopService}
}

func (h *ShopHandler) Create(c *gin.Context) {
	userID := getUserID(c)
	var req model.ShopCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	shop, err := h.shopService.Create(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, shop)
}

func (h *ShopHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的店铺ID")
		return
	}

	shop, err := h.shopService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if shop == nil {
		response.NotFound(c, "店铺不存在")
		return
	}
	response.Success(c, shop)
}

func (h *ShopHandler) GetMyShop(c *gin.Context) {
	userID := getUserID(c)
	shop, err := h.shopService.GetByOwnerID(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if shop == nil {
		response.NotFound(c, "您还没有店铺")
		return
	}
	response.Success(c, shop)
}

func (h *ShopHandler) Update(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的店铺ID")
		return
	}

	var req model.ShopUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	shop, err := h.shopService.Update(id, userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, shop)
}

func (h *ShopHandler) List(c *gin.Context) {
	var req model.ShopListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	shops, total, err := h.shopService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, shops, total, req.Page, req.PerPage)
}

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req model.ProductCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	product, err := h.productService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, product)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	product, err := h.productService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if product == nil {
		response.NotFound(c, "商品不存在")
		return
	}
	response.Success(c, product)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	var req model.ProductUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	product, err := h.productService.Update(id, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, product)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的商品ID")
		return
	}

	if err := h.productService.Delete(id); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *ProductHandler) List(c *gin.Context) {
	var req model.ProductListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	products, total, err := h.productService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, products, total, req.Page, req.PerPage)
}
