package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req model.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.authService.Register(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Created(c, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.authService.Login(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	response.Success(c, result)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID := getUserID(c)
	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if user == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	response.Success(c, user)
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID := getUserID(c)
	var req model.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	user, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, user)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID := getUserID(c)
	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.authService.ChangePassword(userID, &req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "密码修改成功", nil)
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的用户ID")
		return
	}

	user, err := h.userService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if user == nil {
		response.NotFound(c, "用户不存在")
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) List(c *gin.Context) {
	var req model.UserListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	users, total, err := h.userService.List(&req)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, users, total, req.Page, req.PerPage)
}

func (h *UserHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的用户ID")
		return
	}

	var body struct {
		Status int `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := h.userService.UpdateStatus(id, body.Status); err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessWithMessage(c, "状态更新成功", nil)
}

func (h *UserHandler) ListAddresses(c *gin.Context) {
	userID := getUserID(c)
	addrs, err := h.userService.ListAddresses(userID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, addrs)
}

func (h *UserHandler) CreateAddress(c *gin.Context) {
	userID := getUserID(c)
	var req model.AddressCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	addr, err := h.userService.CreateAddress(userID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, addr)
}

func (h *UserHandler) UpdateAddress(c *gin.Context) {
	userID := getUserID(c)
	addrID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的地址ID")
		return
	}

	var req model.AddressUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	addr, err := h.userService.UpdateAddress(userID, addrID, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, addr)
}

func (h *UserHandler) DeleteAddress(c *gin.Context) {
	userID := getUserID(c)
	addrID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的地址ID")
		return
	}

	if err := h.userService.DeleteAddress(userID, addrID); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func getUserID(c *gin.Context) int64 {
	id, _ := c.Get("userID")
	if id == nil {
		return 0
	}
	return id.(int64)
}

func getUserRole(c *gin.Context) string {
	role, _ := c.Get("userRole")
	if role == nil {
		return ""
	}
	return role.(string)
}
