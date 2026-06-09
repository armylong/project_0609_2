package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type CartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) AddItem(item *model.CartItem) error {
	_, err := r.db.Exec(`INSERT INTO cart_items (user_id, product_id, sku_id, quantity, is_checked) VALUES (?, ?, ?, ?, ?) ON CONFLICT(user_id, product_id, sku_id) DO UPDATE SET quantity = quantity + ?, updated_at = CURRENT_TIMESTAMP`,
		item.UserID, item.ProductID, item.SKUID, item.Quantity, item.IsChecked, item.Quantity)
	return err
}

func (r *CartRepository) GetByID(id int64) (*model.CartItem, error) {
	item := &model.CartItem{}
	err := r.db.QueryRow(`SELECT id, user_id, product_id, sku_id, quantity, is_checked, created_at, updated_at FROM cart_items WHERE id = ?`, id).
		Scan(&item.ID, &item.UserID, &item.ProductID, &item.SKUID, &item.Quantity, &item.IsChecked, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *CartRepository) GetByUserAndProduct(userID, productID, skuID int64) (*model.CartItem, error) {
	item := &model.CartItem{}
	err := r.db.QueryRow(`SELECT id, user_id, product_id, sku_id, quantity, is_checked, created_at, updated_at FROM cart_items WHERE user_id = ? AND product_id = ? AND sku_id = ?`, userID, productID, skuID).
		Scan(&item.ID, &item.UserID, &item.ProductID, &item.SKUID, &item.Quantity, &item.IsChecked, &item.CreatedAt, &item.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *CartRepository) UpdateQuantity(id, quantity int64) error {
	_, err := r.db.Exec(`UPDATE cart_items SET quantity = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, quantity, id)
	return err
}

func (r *CartRepository) UpdateChecked(id int64, isChecked int) error {
	_, err := r.db.Exec(`UPDATE cart_items SET is_checked = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, isChecked, id)
	return err
}

func (r *CartRepository) UpdateCheckedByUser(userID int64, itemIDs []int64, isChecked int) error {
	if len(itemIDs) == 0 {
		return nil
	}
	placeholders := ""
	args := []interface{}{isChecked, userID}
	for i, id := range itemIDs {
		if i > 0 {
			placeholders += ","
		}
		placeholders += "?"
		args = append(args, id)
	}
	_, err := r.db.Exec(fmt.Sprintf(`UPDATE cart_items SET is_checked = ?, updated_at = CURRENT_TIMESTAMP WHERE user_id = ? AND id IN (%s)`, placeholders), args...)
	return err
}

func (r *CartRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE id = ?`, id)
	return err
}

func (r *CartRepository) DeleteByUser(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM cart_items WHERE user_id = ?`, userID)
	return err
}

func (r *CartRepository) ListByUser(userID int64) ([]*model.CartItem, error) {
	rows, err := r.db.Query(`SELECT id, user_id, product_id, sku_id, quantity, is_checked, created_at, updated_at FROM cart_items WHERE user_id = ? ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*model.CartItem{}
	for rows.Next() {
		item := &model.CartItem{}
		err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.SKUID, &item.Quantity, &item.IsChecked, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *CartRepository) ListCheckedByUser(userID int64) ([]*model.CartItem, error) {
	rows, err := r.db.Query(`SELECT id, user_id, product_id, sku_id, quantity, is_checked, created_at, updated_at FROM cart_items WHERE user_id = ? AND is_checked = 1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*model.CartItem{}
	for rows.Next() {
		item := &model.CartItem{}
		err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.SKUID, &item.Quantity, &item.IsChecked, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *CartRepository) CountByUser(userID int64) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COALESCE(SUM(quantity), 0) FROM cart_items WHERE user_id = ?`, userID).Scan(&count)
	return count, err
}
