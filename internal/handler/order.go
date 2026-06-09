package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/response"
)

type CartHandler struct {
	cartService *service.CartService
}

func NewCartHandler(cartService *service.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

func (h *CartHandler) AddItem(c *gin.Context) {
	userID := getUserID(c)
	var req model.CartAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	item, err := h.cartService.AddItem(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, item)
}

func (h *CartHandler) UpdateItem(c *gin.Context) {
	userID := getUserID(c)
	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的购物车项ID")
		return
	}

	var req model.CartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.cartService.UpdateItem(userID, itemID, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "更新成功", nil)
}

func (h *CartHandler) DeleteItem(c *gin.Context) {
	userID := getUserID(c)
	itemID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的购物车项ID")
		return
	}

	if err := h.cartService.DeleteItem(userID, itemID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *CartHandler) CheckItems(c *gin.Context) {
	userID := getUserID(c)
	var req model.CartCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.cartService.CheckItems(userID, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "更新成功", nil)
}

func (h *CartHandler) GetSummary(c *gin.Context) {
	userID := getUserID(c)
	summary, err := h.cartService.GetSummary(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, summary)
}

func (h *CartHandler) Clear(c *gin.Context) {
	userID := getUserID(c)
	if err := h.cartService.Clear(userID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "清空成功", nil)
}

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *gin.Context) {
	userID := getUserID(c)
	var req model.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	order, err := h.orderService.Create(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, order)
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	order, err := h.orderService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if order == nil {
		response.NotFound(c, "订单不存在")
		return
	}
	response.Success(c, order)
}

func (h *OrderHandler) GetByOrderNo(c *gin.Context) {
	orderNo := c.Param("order_no")
	order, err := h.orderService.GetByOrderNo(orderNo)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if order == nil {
		response.NotFound(c, "订单不存在")
		return
	}
	response.Success(c, order)
}

func (h *OrderHandler) Pay(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	var req model.OrderPayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.orderService.Pay(id, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "支付成功", nil)
}

func (h *OrderHandler) Ship(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	var req model.OrderShipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.orderService.Ship(id, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "发货成功", nil)
}

func (h *OrderHandler) Receive(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	if err := h.orderService.Receive(id); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "确认收货成功", nil)
}

func (h *OrderHandler) Cancel(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	var req model.OrderCancelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.orderService.Cancel(id, userID, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "取消成功", nil)
}

func (h *OrderHandler) List(c *gin.Context) {
	var req model.OrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	orders, total, err := h.orderService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, orders, total, req.Page, req.PerPage)
}

func (h *OrderHandler) ListByUser(c *gin.Context) {
	userID := getUserID(c)
	var req model.OrderListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	orders, total, err := h.orderService.ListByUser(userID, &req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, orders, total, req.Page, req.PerPage)
}

func (h *OrderHandler) GetLogs(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的订单ID")
		return
	}

	logs, err := h.orderService.GetLogs(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, logs)
}
