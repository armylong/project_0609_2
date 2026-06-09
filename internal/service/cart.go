package service

import (
	"errors"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
)

type CartService struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartService(cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *CartService {
	return &CartService{cartRepo: cartRepo, productRepo: productRepo}
}

func (s *CartService) AddItem(userID int64, req *model.CartAddRequest) (*model.CartItem, error) {
	product, err := s.productRepo.GetByID(req.ProductID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("商品不存在")
	}
	if product.Status != 1 || product.IsOnSale != 1 {
		return nil, errors.New("商品已下架")
	}

	if req.SKUID > 0 {
		sku, err := s.productRepo.GetSKUByID(req.SKUID)
		if err != nil {
			return nil, err
		}
		if sku == nil {
			return nil, errors.New("SKU不存在")
		}
		if sku.Stock < req.Quantity {
			return nil, errors.New("库存不足")
		}
	} else {
		if product.Stock < req.Quantity {
			return nil, errors.New("库存不足")
		}
	}

	item := &model.CartItem{
		UserID:    userID,
		ProductID: req.ProductID,
		SKUID:     req.SKUID,
		Quantity:  req.Quantity,
		IsChecked: 1,
	}

	if err := s.cartRepo.AddItem(item); err != nil {
		return nil, err
	}

	existing, _ := s.cartRepo.GetByUserAndProduct(userID, req.ProductID, req.SKUID)
	if existing != nil {
		return existing, nil
	}
	return item, nil
}

func (s *CartService) UpdateItem(userID, itemID int64, req *model.CartUpdateRequest) error {
	item, err := s.cartRepo.GetByID(itemID)
	if err != nil {
		return err
	}
	if item == nil || item.UserID != userID {
		return errors.New("购物车项不存在")
	}

	if req.Quantity != nil {
		if *req.Quantity <= 0 {
			return s.cartRepo.Delete(itemID)
		}
		return s.cartRepo.UpdateQuantity(itemID, int64(*req.Quantity))
	}
	if req.IsChecked != nil {
		return s.cartRepo.UpdateChecked(itemID, *req.IsChecked)
	}
	return nil
}

func (s *CartService) DeleteItem(userID, itemID int64) error {
	item, err := s.cartRepo.GetByID(itemID)
	if err != nil {
		return err
	}
	if item == nil || item.UserID != userID {
		return errors.New("购物车项不存在")
	}
	return s.cartRepo.Delete(itemID)
}

func (s *CartService) CheckItems(userID int64, req *model.CartCheckRequest) error {
	return s.cartRepo.UpdateCheckedByUser(userID, req.ItemIDs, req.Checked)
}

func (s *CartService) GetSummary(userID int64) (*model.CartSummary, error) {
	items, err := s.cartRepo.ListByUser(userID)
	if err != nil {
		return nil, err
	}

	summary := &model.CartSummary{}
	for _, item := range items {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil || product == nil {
			continue
		}

		item.Product = product
		if item.SKUID > 0 {
			sku, _ := s.productRepo.GetSKUByID(item.SKUID)
			if sku != nil {
				item.SKUInfo = &model.ProductSKU{
					ID:        sku.ID,
					ProductID: sku.ProductID,
					SKU:       sku.SKU,
					SpecValues: sku.SpecValues,
					Price:     sku.Price,
					Stock:     sku.Stock,
					Image:     sku.Image,
				}
			}
		}

		price := product.Price
		if item.SKUInfo != nil {
			price = item.SKUInfo.Price
		}

		summary.TotalCount += item.Quantity
		summary.TotalAmount += price * float64(item.Quantity)
		if item.IsChecked == 1 {
			summary.CheckedCount += item.Quantity
			summary.CheckedAmount += price * float64(item.Quantity)
		}
	}

	summary.Items = make([]*model.CartItem, len(items))
	for i, item := range items {
		summary.Items[i] = item
	}

	return summary, nil
}

func (s *CartService) Clear(userID int64) error {
	return s.cartRepo.DeleteByUser(userID)
}
