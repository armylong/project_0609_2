package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/service"
	"ecommerce-platform_zzl/pkg/response"
)

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler(categoryService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var req model.CategoryCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	cat, err := h.categoryService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, cat)
}

func (h *CategoryHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的分类ID")
		return
	}

	cat, err := h.categoryService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if cat == nil {
		response.NotFound(c, "分类不存在")
		return
	}
	response.Success(c, cat)
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的分类ID")
		return
	}

	var req model.CategoryUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	cat, err := h.categoryService.Update(id, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, cat)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的分类ID")
		return
	}

	if err := h.categoryService.Delete(id); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *CategoryHandler) List(c *gin.Context) {
	var parentID *int64
	if pid := c.Query("parent_id"); pid != "" {
		v, err := strconv.ParseInt(pid, 10, 64)
		if err == nil {
			parentID = &v
		}
	}

	cats, err := h.categoryService.List(parentID)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, cats)
}

func (h *CategoryHandler) GetTree(c *gin.Context) {
	tree, err := h.categoryService.GetTree()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, tree)
}

type BrandHandler struct {
	brandService *service.BrandService
}

func NewBrandHandler(brandService *service.BrandService) *BrandHandler {
	return &BrandHandler{brandService: brandService}
}

func (h *BrandHandler) Create(c *gin.Context) {
	var req model.BrandCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	brand, err := h.brandService.Create(&req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Created(c, brand)
}

func (h *BrandHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的品牌ID")
		return
	}

	brand, err := h.brandService.GetByID(id)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	if brand == nil {
		response.NotFound(c, "品牌不存在")
		return
	}
	response.Success(c, brand)
}

func (h *BrandHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的品牌ID")
		return
	}

	var req model.BrandUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	brand, err := h.brandService.Update(id, &req)
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.Success(c, brand)
}

func (h *BrandHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "无效的品牌ID")
		return
	}

	if err := h.brandService.Delete(id); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	response.SuccessWithMessage(c, "删除成功", nil)
}

func (h *BrandHandler) List(c *gin.Context) {
	page := parseInt(c.Query("page"), 1)
	perPage := parseInt(c.Query("per_page"), 20)
	keyword := c.Query("keyword")

	brands, total, err := h.brandService.List(page, perPage, keyword)
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.SuccessPage(c, brands, total, page, perPage)
}

func (h *BrandHandler) GetAll(c *gin.Context) {
	brands, err := h.brandService.GetAll()
	if err != nil {
		response.InternalError(c, err.Error())
		return
	}
	response.Success(c, brands)
}

func parseInt(s string, defaultVal int) int {
	v, err := strconv.Atoi(s)
	if err != nil || v <= 0 {
		return defaultVal
	}
	return v
}
