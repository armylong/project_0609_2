package service

import (
	"errors"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
	"ecommerce-platform_zzl/internal/repository"
	"ecommerce-platform_zzl/pkg/utils"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	productRepo *repository.ProductRepository
	cartRepo    *repository.CartRepository
	couponRepo  *repository.CouponRepository
	userRepo    *repository.UserRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, productRepo *repository.ProductRepository, cartRepo *repository.CartRepository, couponRepo *repository.CouponRepository, userRepo *repository.UserRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, productRepo: productRepo, cartRepo: cartRepo, couponRepo: couponRepo, userRepo: userRepo}
}

func (s *OrderService) Create(userID int64, req *model.OrderCreateRequest) (*model.Order, error) {
	addr, err := s.userRepo.GetAddressByID(req.AddressID)
	if err != nil {
		return nil, err
	}
	if addr == nil || addr.UserID != userID {
		return nil, errors.New("收货地址不存在")
	}

	var totalAmount float64
	var shopID int64
	orderItems := []*model.OrderItem{}

	for _, item := range req.Items {
		product, err := s.productRepo.GetByID(item.ProductID)
		if err != nil {
			return nil, err
		}
		if product == nil || product.Status != 1 || product.IsOnSale != 1 {
			return nil, fmt.Errorf("商品 %d 不存在或已下架", item.ProductID)
		}

		price := product.Price
		skuDesc := ""
		if item.SKUID > 0 {
			sku, err := s.productRepo.GetSKUByID(item.SKUID)
			if err != nil {
				return nil, err
			}
			if sku == nil {
				return nil, fmt.Errorf("SKU %d 不存在", item.SKUID)
			}
			if sku.Stock < item.Quantity {
				return nil, fmt.Errorf("商品 %s 库存不足", product.Name)
			}
			price = sku.Price
			skuDesc = sku.SpecValues
		} else {
			if product.Stock < item.Quantity {
				return nil, fmt.Errorf("商品 %s 库存不足", product.Name)
			}
		}

		itemTotal := price * float64(item.Quantity)
		totalAmount += itemTotal
		shopID = product.ShopID

		orderItems = append(orderItems, &model.OrderItem{
			ProductID:   item.ProductID,
			SKUID:       item.SKUID,
			ProductName: product.Name,
			SKUDesc:     skuDesc,
			Image:       product.MainImage,
			Price:       price,
			Quantity:    item.Quantity,
			TotalAmount: itemTotal,
		})
	}

	var discountAmount float64
	if req.CouponID > 0 {
		coupon, err := s.couponRepo.GetByID(req.CouponID)
		if err != nil {
			return nil, err
		}
		if coupon == nil || coupon.Status != 1 {
			return nil, errors.New("优惠券无效")
		}
		if totalAmount < coupon.MinAmount {
			return nil, errors.New("未达到优惠券使用门槛")
		}

		switch coupon.Type {
		case model.CouponTypeFixed:
			discountAmount = coupon.Value
		case model.CouponTypePercent:
			discountAmount = totalAmount * coupon.Value / 100
			if coupon.MaxDiscount > 0 && discountAmount > coupon.MaxDiscount {
				discountAmount = coupon.MaxDiscount
			}
		}

		if discountAmount > totalAmount {
			discountAmount = totalAmount
		}
	}

	payAmount := totalAmount - discountAmount
	freightAmount := 0.0
	if payAmount < 99 {
		freightAmount = 10.0
	}
	payAmount += freightAmount

	order := &model.Order{
		OrderNo:          utils.GenerateOrderNo("EC"),
		UserID:           userID,
		ShopID:           shopID,
		TotalAmount:      totalAmount,
		PayAmount:        payAmount,
		FreightAmount:    freightAmount,
		DiscountAmount:   discountAmount,
		ShippingName:     addr.Name,
		ShippingPhone:    addr.Phone,
		ShippingProvince: addr.Province,
		ShippingCity:     addr.City,
		ShippingDistrict: addr.District,
		ShippingAddress:  addr.Address,
		Status:           model.OrderStatusPending,
		BuyerMessage:     req.BuyerMessage,
		AutoConfirmDays:  15,
	}

	orderID, err := s.orderRepo.Create(order)
	if err != nil {
		return nil, err
	}

	for _, item := range orderItems {
		item.OrderID = orderID
		if err := s.orderRepo.CreateItem(item); err != nil {
			return nil, err
		}

		if item.SKUID > 0 {
			_ = s.productRepo.UpdateSKUStock(item.SKUID, -item.Quantity)
		}
		_ = s.productRepo.UpdateStock(item.ProductID, -item.Quantity)
		_ = s.productRepo.UpdateSold(item.ProductID, item.Quantity)
	}

	if req.CouponID > 0 {
		uc, _ := s.couponRepo.GetUserCoupon(userID, req.CouponID)
		if uc != nil {
			_ = s.couponRepo.UseUserCoupon(uc.ID, orderID)
			_ = s.couponRepo.IncrementUsed(req.CouponID)
		}
	}

	for _, item := range req.Items {
		_ = s.cartRepo.Delete(item.ProductID * -1)
	}

	_ = s.orderRepo.CreateLog(&model.OrderLog{
		OrderID:  orderID,
		Operator: "system",
		Action:   "create",
		Content:  "订单创建",
	})

	return s.orderRepo.GetByID(orderID)
}

func (s *OrderService) GetByID(id int64) (*model.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil || order == nil {
		return order, err
	}

	items, _ := s.orderRepo.GetItems(id)
	order.Items = make([]*model.OrderItem, len(items))
	for i, item := range items {
		order.Items[i] = item
	}
	return order, nil
}

func (s *OrderService) GetByOrderNo(orderNo string) (*model.Order, error) {
	order, err := s.orderRepo.GetByOrderNo(orderNo)
	if err != nil || order == nil {
		return order, err
	}

	items, _ := s.orderRepo.GetItems(order.ID)
	order.Items = make([]*model.OrderItem, len(items))
	for i, item := range items {
		order.Items[i] = item
	}
	return order, nil
}

func (s *OrderService) Pay(orderID int64, req *model.OrderPayRequest) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("订单不存在")
	}
	if order.Status != model.OrderStatusPending {
		return errors.New("订单状态不允许支付")
	}

	paymentNo := utils.GenerateOrderNo("PAY")
	if err := s.orderRepo.Pay(orderID, req.PaymentMethod, paymentNo); err != nil {
		return err
	}

	_ = s.orderRepo.CreateLog(&model.OrderLog{
		OrderID:  orderID,
		Operator: "buyer",
		Action:   "pay",
		Content:  fmt.Sprintf("支付成功，支付方式：%s", req.PaymentMethod),
	})
	return nil
}

func (s *OrderService) Ship(orderID int64, req *model.OrderShipRequest) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("订单不存在")
	}
	if order.Status != model.OrderStatusPaid {
		return errors.New("订单状态不允许发货")
	}

	if err := s.orderRepo.Ship(orderID, req.ShippingNo, req.ShippingCompany); err != nil {
		return err
	}

	_ = s.orderRepo.CreateLog(&model.OrderLog{
		OrderID:  orderID,
		Operator: "seller",
		Action:   "ship",
		Content:  fmt.Sprintf("已发货，快递公司：%s，运单号：%s", req.ShippingCompany, req.ShippingNo),
	})
	return nil
}

func (s *OrderService) Receive(orderID int64) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("订单不存在")
	}
	if order.Status != model.OrderStatusShipped {
		return errors.New("订单状态不允许确认收货")
	}

	if err := s.orderRepo.Receive(orderID); err != nil {
		return err
	}

	_ = s.orderRepo.CreateLog(&model.OrderLog{
		OrderID:  orderID,
		Operator: "buyer",
		Action:   "receive",
		Content:  "确认收货",
	})
	return nil
}

func (s *OrderService) Complete(orderID int64) error {
	return s.orderRepo.Complete(orderID)
}

func (s *OrderService) Cancel(orderID int64, userID int64, req *model.OrderCancelRequest) error {
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errors.New("订单不存在")
	}
	if order.UserID != userID {
		return errors.New("无权操作此订单")
	}
	if order.Status > model.OrderStatusPaid {
		return errors.New("订单状态不允许取消")
	}

	reason := req.Reason
	if reason == "" {
		reason = "买家取消"
	}

	if err := s.orderRepo.Cancel(orderID, reason); err != nil {
		return err
	}

	items, _ := s.orderRepo.GetItems(orderID)
	for _, item := range items {
		if item.SKUID > 0 {
			_ = s.productRepo.UpdateSKUStock(item.SKUID, item.Quantity)
		}
		_ = s.productRepo.UpdateStock(item.ProductID, item.Quantity)
	}

	_ = s.orderRepo.CreateLog(&model.OrderLog{
		OrderID:  orderID,
		Operator: "buyer",
		Action:   "cancel",
		Content:  fmt.Sprintf("订单取消，原因：%s", reason),
	})
	return nil
}

func (s *OrderService) List(req *model.OrderListRequest) ([]*model.Order, int64, error) {
	return s.orderRepo.List(req)
}

func (s *OrderService) ListByUser(userID int64, req *model.OrderListRequest) ([]*model.Order, int64, error) {
	return s.orderRepo.ListByUser(userID, req)
}

func (s *OrderService) GetLogs(orderID int64) ([]*model.OrderLog, error) {
	return s.orderRepo.GetLogs(orderID)
}
