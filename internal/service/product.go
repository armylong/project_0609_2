package service

import (
	"errors"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
	"ecommerce-platform_zzl/pkg/utils"
)

type ShopService struct {
	shopRepo *repository.ShopRepository
}

func NewShopService(shopRepo *repository.ShopRepository) *ShopService {
	return &ShopService{shopRepo: shopRepo}
}

func (s *ShopService) Create(ownerID int64, req *model.ShopCreateRequest) (*model.Shop, error) {
	existing, err := s.shopRepo.GetByOwnerID(ownerID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("您已拥有店铺")
	}

	shop := &model.Shop{
		Name:        req.Name,
		OwnerID:     ownerID,
		Logo:        req.Logo,
		Description: req.Description,
		Notice:      req.Notice,
		Status:      1,
		Level:       1,
	}
	if err := s.shopRepo.Create(shop); err != nil {
		return nil, err
	}
	return s.shopRepo.GetByOwnerID(ownerID)
}

func (s *ShopService) GetByID(id int64) (*model.Shop, error) {
	return s.shopRepo.GetByID(id)
}

func (s *ShopService) GetByOwnerID(ownerID int64) (*model.Shop, error) {
	return s.shopRepo.GetByOwnerID(ownerID)
}

func (s *ShopService) Update(id, ownerID int64, req *model.ShopUpdateRequest) (*model.Shop, error) {
	shop, err := s.shopRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if shop == nil {
		return nil, errors.New("店铺不存在")
	}
	if shop.OwnerID != ownerID {
		return nil, errors.New("无权操作此店铺")
	}

	if req.Name != "" {
		shop.Name = req.Name
	}
	if req.Logo != "" {
		shop.Logo = req.Logo
	}
	if req.Description != "" {
		shop.Description = req.Description
	}
	if req.Notice != "" {
		shop.Notice = req.Notice
	}
	if req.Status != nil {
		shop.Status = *req.Status
	}

	if err := s.shopRepo.Update(shop); err != nil {
		return nil, err
	}
	return shop, nil
}

func (s *ShopService) List(req *model.ShopListRequest) ([]*model.Shop, int64, error) {
	return s.shopRepo.List(req)
}

type ProductService struct {
	productRepo  *repository.ProductRepository
	categoryRepo *repository.CategoryRepository
	shopRepo     *repository.ShopRepository
}

func NewProductService(productRepo *repository.ProductRepository, categoryRepo *repository.CategoryRepository, shopRepo *repository.ShopRepository) *ProductService {
	return &ProductService{productRepo: productRepo, categoryRepo: categoryRepo, shopRepo: shopRepo}
}

func (s *ProductService) Create(req *model.ProductCreateRequest) (*model.Product, error) {
	shop, err := s.shopRepo.GetByID(req.ShopID)
	if err != nil {
		return nil, err
	}
	if shop == nil {
		return nil, errors.New("店铺不存在")
	}

	cat, err := s.categoryRepo.GetByID(req.CategoryID)
	if err != nil {
		return nil, err
	}
	if cat == nil {
		return nil, errors.New("分类不存在")
	}

	p := &model.Product{
		ShopID:        req.ShopID,
		CategoryID:    req.CategoryID,
		BrandID:       req.BrandID,
		Name:          req.Name,
		Subtitle:      req.Subtitle,
		MainImage:     req.MainImage,
		Images:        req.Images,
		Detail:        req.Detail,
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		CostPrice:     req.CostPrice,
		SKU:           utils.GenerateSKU(),
		Stock:         req.Stock,
		Unit:          req.Unit,
		Weight:        req.Weight,
		IsOnSale:      1,
		Status:        1,
	}
	if p.OriginalPrice == 0 {
		p.OriginalPrice = p.Price
	}
	if p.Stock == 0 && len(req.SKUs) > 0 {
		totalStock := 0
		for _, sku := range req.SKUs {
			totalStock += sku.Stock
		}
		p.Stock = totalStock
	}

	productID, err := s.productRepo.Create(p)
	if err != nil {
		return nil, err
	}

	for i, spec := range req.Specs {
		specModel := &model.ProductSpec{
			ProductID: productID,
			Name:      spec.Name,
			Options:   spec.Values,
			SortOrder: i,
		}
		if err := s.productRepo.CreateSpec(specModel); err != nil {
			return nil, err
		}
	}

	for _, skuInput := range req.SKUs {
		skuModel := &model.ProductSKU{
			ProductID:     productID,
			SKU:           utils.GenerateSKU(),
			SpecValues:    skuInput.SpecValues,
			Price:         skuInput.Price,
			OriginalPrice: skuInput.OriginalPrice,
			Stock:         skuInput.Stock,
			Image:         skuInput.Image,
			Status:        1,
		}
		if err := s.productRepo.CreateSKU(skuModel); err != nil {
			return nil, err
		}
	}

	return s.productRepo.GetByID(productID)
}

func (s *ProductService) GetByID(id int64) (*model.Product, error) {
	p, err := s.productRepo.GetByID(id)
	if err != nil || p == nil {
		return p, err
	}

	specs, _ := s.productRepo.GetSpecs(id)
	p.Specs = specs

	skus, _ := s.productRepo.GetSKUs(id)
	p.SKUs = skus

	if shop, err := s.shopRepo.GetByID(p.ShopID); err == nil && shop != nil {
		p.ShopName = shop.Name
	}
	if cat, err := s.categoryRepo.GetByID(p.CategoryID); err == nil && cat != nil {
		p.CategoryName = cat.Name
	}

	return p, nil
}

func (s *ProductService) Update(id int64, req *model.ProductUpdateRequest) (*model.Product, error) {
	p, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("商品不存在")
	}

	if req.CategoryID != nil {
		p.CategoryID = *req.CategoryID
	}
	if req.BrandID != nil {
		p.BrandID = *req.BrandID
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Subtitle != "" {
		p.Subtitle = req.Subtitle
	}
	if req.MainImage != "" {
		p.MainImage = req.MainImage
	}
	if req.Images != "" {
		p.Images = req.Images
	}
	if req.Detail != "" {
		p.Detail = req.Detail
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.OriginalPrice != nil {
		p.OriginalPrice = *req.OriginalPrice
	}
	if req.CostPrice != nil {
		p.CostPrice = *req.CostPrice
	}
	if req.Stock != nil {
		p.Stock = *req.Stock
	}
	if req.Unit != "" {
		p.Unit = req.Unit
	}
	if req.Weight != nil {
		p.Weight = *req.Weight
	}
	if req.IsOnSale != nil {
		p.IsOnSale = *req.IsOnSale
	}
	if req.IsNew != nil {
		p.IsNew = *req.IsNew
	}
	if req.IsHot != nil {
		p.IsHot = *req.IsHot
	}
	if req.IsRecommend != nil {
		p.IsRecommend = *req.IsRecommend
	}
	if req.SortOrder != nil {
		p.SortOrder = *req.SortOrder
	}
	if req.Status != nil {
		p.Status = *req.Status
	}

	if err := s.productRepo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductService) Delete(id int64) error {
	_ = s.productRepo.DeleteSpecs(id)
	_ = s.productRepo.DeleteSKUs(id)
	return s.productRepo.Delete(id)
}

func (s *ProductService) List(req *model.ProductListRequest) ([]*model.Product, int64, error) {
	return s.productRepo.List(req)
}

func (s *ProductService) GetSKUByID(id int64) (*model.ProductSKU, error) {
	return s.productRepo.GetSKUByID(id)
}
