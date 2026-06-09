package service

import (
	"errors"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) Create(req *model.CategoryCreateRequest) (*model.Category, error) {
	cat := &model.Category{
		Name:      req.Name,
		ParentID:  req.ParentID,
		Level:     1,
		Icon:      req.Icon,
		SortOrder: req.SortOrder,
		IsNav:     req.IsNav,
		Status:    1,
	}
	if req.ParentID > 0 {
		parent, err := s.categoryRepo.GetByID(req.ParentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, errors.New("父级分类不存在")
		}
		cat.Level = parent.Level + 1
	}

	if err := s.categoryRepo.Create(cat); err != nil {
		return nil, err
	}
	return s.categoryRepo.GetByID(cat.ID)
}

func (s *CategoryService) GetByID(id int64) (*model.Category, error) {
	return s.categoryRepo.GetByID(id)
}

func (s *CategoryService) Update(id int64, req *model.CategoryUpdateRequest) (*model.Category, error) {
	cat, err := s.categoryRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("分类不存在")
	}

	if req.Name != "" {
		cat.Name = req.Name
	}
	if req.Icon != "" {
		cat.Icon = req.Icon
	}
	if req.SortOrder != nil {
		cat.SortOrder = *req.SortOrder
	}
	if req.IsNav != nil {
		cat.IsNav = *req.IsNav
	}
	if req.Status != nil {
		cat.Status = *req.Status
	}

	if err := s.categoryRepo.Update(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *CategoryService) Delete(id int64) error {
	hasChildren, err := s.categoryRepo.HasChildren(id)
	if err != nil {
		return err
	}
	if hasChildren {
		return errors.New("该分类下有子分类，无法删除")
	}
	hasProducts, err := s.categoryRepo.HasProducts(id)
	if err != nil {
		return err
	}
	if hasProducts {
		return errors.New("该分类下有商品，无法删除")
	}
	return s.categoryRepo.Delete(id)
}

func (s *CategoryService) List(parentID *int64) ([]*model.Category, error) {
	return s.categoryRepo.List(parentID)
}

func (s *CategoryService) GetTree() ([]*model.Category, error) {
	all, err := s.categoryRepo.GetAll()
	if err != nil {
		return nil, err
	}

	nodeMap := make(map[int64]*model.Category)
	for _, cat := range all {
		cat.Children = []*model.Category{}
		nodeMap[cat.ID] = cat
	}

	roots := []*model.Category{}
	for _, cat := range all {
		if cat.ParentID == 0 {
			roots = append(roots, cat)
		} else {
			if parent, ok := nodeMap[cat.ParentID]; ok {
				parent.Children = append(parent.Children, cat)
			}
		}
	}
	return roots, nil
}

type BrandService struct {
	brandRepo *repository.BrandRepository
}

func NewBrandService(brandRepo *repository.BrandRepository) *BrandService {
	return &BrandService{brandRepo: brandRepo}
}

func (s *BrandService) Create(req *model.BrandCreateRequest) (*model.Brand, error) {
	brand := &model.Brand{
		Name:        req.Name,
		Logo:        req.Logo,
		Description: req.Description,
		SortOrder:   req.SortOrder,
		Status:      1,
	}
	if err := s.brandRepo.Create(brand); err != nil {
		return nil, err
	}
	return s.brandRepo.GetByID(brand.ID)
}

func (s *BrandService) GetByID(id int64) (*model.Brand, error) {
	return s.brandRepo.GetByID(id)
}

func (s *BrandService) Update(id int64, req *model.BrandUpdateRequest) (*model.Brand, error) {
	brand, err := s.brandRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if brand == nil {
		return nil, errors.New("品牌不存在")
	}

	if req.Name != "" {
		brand.Name = req.Name
	}
	if req.Logo != "" {
		brand.Logo = req.Logo
	}
	if req.Description != "" {
		brand.Description = req.Description
	}
	if req.SortOrder != nil {
		brand.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		brand.Status = *req.Status
	}

	if err := s.brandRepo.Update(brand); err != nil {
		return nil, err
	}
	return brand, nil
}

func (s *BrandService) Delete(id int64) error {
	return s.brandRepo.Delete(id)
}

func (s *BrandService) List(page, perPage int, keyword string) ([]*model.Brand, int64, error) {
	return s.brandRepo.List(page, perPage, keyword)
}

func (s *BrandService) GetAll() ([]*model.Brand, error) {
	return s.brandRepo.GetAll()
}
