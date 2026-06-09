package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *model.Order) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO orders (order_no, user_id, shop_id, total_amount, pay_amount, freight_amount, discount_amount, payment_method, shipping_name, shipping_phone, shipping_province, shipping_city, shipping_district, shipping_address, status, buyer_message, auto_confirm_days) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		order.OrderNo, order.UserID, order.ShopID, order.TotalAmount, order.PayAmount, order.FreightAmount, order.DiscountAmount, order.PaymentMethod, order.ShippingName, order.ShippingPhone, order.ShippingProvince, order.ShippingCity, order.ShippingDistrict, order.ShippingAddress, order.Status, order.BuyerMessage, order.AutoConfirmDays)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *OrderRepository) GetByID(id int64) (*model.Order, error) {
	order := &model.Order{}
	err := r.db.QueryRow(`SELECT id, order_no, user_id, shop_id, total_amount, pay_amount, freight_amount, discount_amount, payment_method, payment_no, payment_at, shipping_name, shipping_phone, shipping_province, shipping_city, shipping_district, shipping_address, shipping_no, shipping_company, shipped_at, received_at, status, buyer_message, seller_message, cancel_reason, auto_confirm_days, created_at, updated_at FROM orders WHERE id = ?`, id).
		Scan(&order.ID, &order.OrderNo, &order.UserID, &order.ShopID, &order.TotalAmount, &order.PayAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaymentMethod, &order.PaymentNo, &order.PaymentAt, &order.ShippingName, &order.ShippingPhone, &order.ShippingProvince, &order.ShippingCity, &order.ShippingDistrict, &order.ShippingAddress, &order.ShippingNo, &order.ShippingCompany, &order.ShippedAt, &order.ReceivedAt, &order.Status, &order.BuyerMessage, &order.SellerMessage, &order.CancelReason, &order.AutoConfirmDays, &order.CreatedAt, &order.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *OrderRepository) GetByOrderNo(orderNo string) (*model.Order, error) {
	order := &model.Order{}
	err := r.db.QueryRow(`SELECT id, order_no, user_id, shop_id, total_amount, pay_amount, freight_amount, discount_amount, payment_method, payment_no, payment_at, shipping_name, shipping_phone, shipping_province, shipping_city, shipping_district, shipping_address, shipping_no, shipping_company, shipped_at, received_at, status, buyer_message, seller_message, cancel_reason, auto_confirm_days, created_at, updated_at FROM orders WHERE order_no = ?`, orderNo).
		Scan(&order.ID, &order.OrderNo, &order.UserID, &order.ShopID, &order.TotalAmount, &order.PayAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaymentMethod, &order.PaymentNo, &order.PaymentAt, &order.ShippingName, &order.ShippingPhone, &order.ShippingProvince, &order.ShippingCity, &order.ShippingDistrict, &order.ShippingAddress, &order.ShippingNo, &order.ShippingCompany, &order.ShippedAt, &order.ReceivedAt, &order.Status, &order.BuyerMessage, &order.SellerMessage, &order.CancelReason, &order.AutoConfirmDays, &order.CreatedAt, &order.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *OrderRepository) UpdateStatus(id int64, status int) error {
	_, err := r.db.Exec(`UPDATE orders SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, status, id)
	return err
}

func (r *OrderRepository) Pay(id int64, paymentMethod, paymentNo string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = 1, payment_method = ?, payment_no = ?, payment_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, paymentMethod, paymentNo, id)
	return err
}

func (r *OrderRepository) Ship(id int64, shippingNo, shippingCompany string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = 2, shipping_no = ?, shipping_company = ?, shipped_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, shippingNo, shippingCompany, id)
	return err
}

func (r *OrderRepository) Receive(id int64) error {
	_, err := r.db.Exec(`UPDATE orders SET status = 3, received_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id)
	return err
}

func (r *OrderRepository) Complete(id int64) error {
	_, err := r.db.Exec(`UPDATE orders SET status = 4, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id)
	return err
}

func (r *OrderRepository) Cancel(id int64, reason string) error {
	_, err := r.db.Exec(`UPDATE orders SET status = 5, cancel_reason = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, reason, id)
	return err
}

func (r *OrderRepository) UpdateShipping(id int64, name, phone, province, city, district, address string) error {
	_, err := r.db.Exec(`UPDATE orders SET shipping_name=?, shipping_phone=?, shipping_province=?, shipping_city=?, shipping_district=?, shipping_address=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		name, phone, province, city, district, address, id)
	return err
}

func (r *OrderRepository) List(req *model.OrderListRequest) ([]*model.Order, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}
	if req.OrderNo != "" {
		where += " AND order_no LIKE ?"
		args = append(args, "%"+req.OrderNo+"%")
	}
	if req.StartAt != "" {
		where += " AND created_at >= ?"
		args = append(args, req.StartAt)
	}
	if req.EndAt != "" {
		where += " AND created_at <= ?"
		args = append(args, req.EndAt)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", where)
	if err := r.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := req.Page
	perPage := req.PerPage
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	query := fmt.Sprintf(`SELECT id, order_no, user_id, shop_id, total_amount, pay_amount, freight_amount, discount_amount, payment_method, payment_no, payment_at, shipping_name, shipping_phone, shipping_province, shipping_city, shipping_district, shipping_address, shipping_no, shipping_company, shipped_at, received_at, status, buyer_message, seller_message, cancel_reason, auto_confirm_days, created_at, updated_at FROM orders %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orders := []*model.Order{}
	for rows.Next() {
		order := &model.Order{}
		err := rows.Scan(&order.ID, &order.OrderNo, &order.UserID, &order.ShopID, &order.TotalAmount, &order.PayAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaymentMethod, &order.PaymentNo, &order.PaymentAt, &order.ShippingName, &order.ShippingPhone, &order.ShippingProvince, &order.ShippingCity, &order.ShippingDistrict, &order.ShippingAddress, &order.ShippingNo, &order.ShippingCompany, &order.ShippedAt, &order.ReceivedAt, &order.Status, &order.BuyerMessage, &order.SellerMessage, &order.CancelReason, &order.AutoConfirmDays, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}
	return orders, total, nil
}

func (r *OrderRepository) ListByUser(userID int64, req *model.OrderListRequest) ([]*model.Order, int64, error) {
	where := "WHERE user_id = ?"
	args := []interface{}{userID}

	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM orders %s", where)
	if err := r.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	page := req.Page
	perPage := req.PerPage
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	query := fmt.Sprintf(`SELECT id, order_no, user_id, shop_id, total_amount, pay_amount, freight_amount, discount_amount, payment_method, payment_no, payment_at, shipping_name, shipping_phone, shipping_province, shipping_city, shipping_district, shipping_address, shipping_no, shipping_company, shipped_at, received_at, status, buyer_message, seller_message, cancel_reason, auto_confirm_days, created_at, updated_at FROM orders %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	orders := []*model.Order{}
	for rows.Next() {
		order := &model.Order{}
		err := rows.Scan(&order.ID, &order.OrderNo, &order.UserID, &order.ShopID, &order.TotalAmount, &order.PayAmount, &order.FreightAmount, &order.DiscountAmount, &order.PaymentMethod, &order.PaymentNo, &order.PaymentAt, &order.ShippingName, &order.ShippingPhone, &order.ShippingProvince, &order.ShippingCity, &order.ShippingDistrict, &order.ShippingAddress, &order.ShippingNo, &order.ShippingCompany, &order.ShippedAt, &order.ReceivedAt, &order.Status, &order.BuyerMessage, &order.SellerMessage, &order.CancelReason, &order.AutoConfirmDays, &order.CreatedAt, &order.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		orders = append(orders, order)
	}
	return orders, total, nil
}

func (r *OrderRepository) CreateItem(item *model.OrderItem) error {
	_, err := r.db.Exec(`INSERT INTO order_items (order_id, product_id, sku_id, product_name, sku_desc, image, price, quantity, total_amount) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.OrderID, item.ProductID, item.SKUID, item.ProductName, item.SKUDesc, item.Image, item.Price, item.Quantity, item.TotalAmount)
	return err
}

func (r *OrderRepository) GetItems(orderID int64) ([]*model.OrderItem, error) {
	rows, err := r.db.Query(`SELECT id, order_id, product_id, sku_id, product_name, sku_desc, image, price, quantity, total_amount FROM order_items WHERE order_id = ?`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*model.OrderItem{}
	for rows.Next() {
		item := &model.OrderItem{}
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.SKUID, &item.ProductName, &item.SKUDesc, &item.Image, &item.Price, &item.Quantity, &item.TotalAmount)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *OrderRepository) CreateLog(log *model.OrderLog) error {
	_, err := r.db.Exec(`INSERT INTO order_logs (order_id, operator, action, content) VALUES (?, ?, ?, ?)`,
		log.OrderID, log.Operator, log.Action, log.Content)
	return err
}

func (r *OrderRepository) GetLogs(orderID int64) ([]*model.OrderLog, error) {
	rows, err := r.db.Query(`SELECT id, order_id, operator, action, content, created_at FROM order_logs WHERE order_id = ? ORDER BY id ASC`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []*model.OrderLog{}
	for rows.Next() {
		log := &model.OrderLog{}
		err := rows.Scan(&log.ID, &log.OrderID, &log.Operator, &log.Action, &log.Content, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *OrderRepository) CountToday() (int64, float64, error) {
	var count int64
	var amount float64
	err := r.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(pay_amount), 0) FROM orders WHERE status >= 1 AND DATE(created_at) = DATE('now')`).Scan(&count, &amount)
	return count, amount, err
}

func (r *OrderRepository) CountMonth() (int64, float64, error) {
	var count int64
	var amount float64
	err := r.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(pay_amount), 0) FROM orders WHERE status >= 1 AND strftime('%Y-%m', created_at) = strftime('%Y-%m', 'now')`).Scan(&count, &amount)
	return count, amount, err
}

func (r *OrderRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&count)
	return count, err
}
