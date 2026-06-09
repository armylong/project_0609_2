package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"ecommerce-platform_zzl/internal/model"
)

type ProductRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(p *model.Product) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO products (shop_id, category_id, brand_id, name, subtitle, main_image, images, detail, price, original_price, cost_price, sku, stock, sold, unit, weight, is_on_sale, is_new, is_hot, is_recommend, sort_order, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ShopID, p.CategoryID, p.BrandID, p.Name, p.Subtitle, p.MainImage, p.Images, p.Detail, p.Price, p.OriginalPrice, p.CostPrice, p.SKU, p.Stock, p.Sold, p.Unit, p.Weight, p.IsOnSale, p.IsNew, p.IsHot, p.IsRecommend, p.SortOrder, p.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ProductRepository) GetByID(id int64) (*model.Product, error) {
	p := &model.Product{}
	err := r.db.QueryRow(`SELECT id, shop_id, category_id, brand_id, name, subtitle, main_image, images, detail, price, original_price, cost_price, sku, stock, sold, unit, weight, is_on_sale, is_new, is_hot, is_recommend, sort_order, status, created_at, updated_at FROM products WHERE id = ?`, id).
		Scan(&p.ID, &p.ShopID, &p.CategoryID, &p.BrandID, &p.Name, &p.Subtitle, &p.MainImage, &p.Images, &p.Detail, &p.Price, &p.OriginalPrice, &p.CostPrice, &p.SKU, &p.Stock, &p.Sold, &p.Unit, &p.Weight, &p.IsOnSale, &p.IsNew, &p.IsHot, &p.IsRecommend, &p.SortOrder, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ProductRepository) Update(p *model.Product) error {
	_, err := r.db.Exec(`UPDATE products SET category_id=?, brand_id=?, name=?, subtitle=?, main_image=?, images=?, detail=?, price=?, original_price=?, cost_price=?, stock=?, unit=?, weight=?, is_on_sale=?, is_new=?, is_hot=?, is_recommend=?, sort_order=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		p.CategoryID, p.BrandID, p.Name, p.Subtitle, p.MainImage, p.Images, p.Detail, p.Price, p.OriginalPrice, p.CostPrice, p.Stock, p.Unit, p.Weight, p.IsOnSale, p.IsNew, p.IsHot, p.IsRecommend, p.SortOrder, p.Status, p.ID)
	return err
}

func (r *ProductRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM products WHERE id=?`, id)
	return err
}

func (r *ProductRepository) UpdateStock(id int64, delta int) error {
	_, err := r.db.Exec(`UPDATE products SET stock = stock + ?, updated_at=CURRENT_TIMESTAMP WHERE id = ?`, delta, id)
	return err
}

func (r *ProductRepository) UpdateSold(id int64, quantity int) error {
	_, err := r.db.Exec(`UPDATE products SET sold = sold + ?, updated_at=CURRENT_TIMESTAMP WHERE id = ?`, quantity, id)
	return err
}

func (r *ProductRepository) List(req *model.ProductListRequest) ([]*model.Product, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.CategoryID != nil {
		where += " AND category_id = ?"
		args = append(args, *req.CategoryID)
	}
	if req.ShopID != nil {
		where += " AND shop_id = ?"
		args = append(args, *req.ShopID)
	}
	if req.BrandID != nil {
		where += " AND brand_id = ?"
		args = append(args, *req.BrandID)
	}
	if req.IsOnSale != nil {
		where += " AND is_on_sale = ?"
		args = append(args, *req.IsOnSale)
	}
	if req.IsNew != nil {
		where += " AND is_new = ?"
		args = append(args, *req.IsNew)
	}
	if req.IsHot != nil {
		where += " AND is_hot = ?"
		args = append(args, *req.IsHot)
	}
	if req.IsRecommend != nil {
		where += " AND is_recommend = ?"
		args = append(args, *req.IsRecommend)
	}
	if req.Keyword != "" {
		where += " AND (name LIKE ? OR subtitle LIKE ?)"
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw)
	}
	if req.MinPrice != nil {
		where += " AND price >= ?"
		args = append(args, *req.MinPrice)
	}
	if req.MaxPrice != nil {
		where += " AND price <= ?"
		args = append(args, *req.MaxPrice)
	}

	where += " AND status = 1"

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM products %s", where)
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

	sortBy := "id"
	sortOrder := "DESC"
	if req.SortBy != "" {
		allowed := map[string]bool{"id": true, "price": true, "sold": true, "created_at": true, "sort_order": true}
		if allowed[req.SortBy] {
			sortBy = req.SortBy
		}
	}
	if strings.ToUpper(req.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}

	query := fmt.Sprintf(`SELECT id, shop_id, category_id, brand_id, name, subtitle, main_image, images, detail, price, original_price, cost_price, sku, stock, sold, unit, weight, is_on_sale, is_new, is_hot, is_recommend, sort_order, status, created_at, updated_at FROM products %s ORDER BY %s %s LIMIT ? OFFSET ?`, where, sortBy, sortOrder)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	products := []*model.Product{}
	for rows.Next() {
		p := &model.Product{}
		err := rows.Scan(&p.ID, &p.ShopID, &p.CategoryID, &p.BrandID, &p.Name, &p.Subtitle, &p.MainImage, &p.Images, &p.Detail, &p.Price, &p.OriginalPrice, &p.CostPrice, &p.SKU, &p.Stock, &p.Sold, &p.Unit, &p.Weight, &p.IsOnSale, &p.IsNew, &p.IsHot, &p.IsRecommend, &p.SortOrder, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		products = append(products, p)
	}
	return products, total, nil
}

func (r *ProductRepository) CreateSpec(spec *model.ProductSpec) error {
	_, err := r.db.Exec(`INSERT INTO product_specs (product_id, name, spec_options, sort_order) VALUES (?, ?, ?, ?)`,
		spec.ProductID, spec.Name, spec.Options, spec.SortOrder)
	return err
}

func (r *ProductRepository) GetSpecs(productID int64) ([]model.ProductSpec, error) {
	rows, err := r.db.Query(`SELECT id, product_id, name, spec_options, sort_order FROM product_specs WHERE product_id = ? ORDER BY sort_order ASC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	specs := []model.ProductSpec{}
	for rows.Next() {
		var spec model.ProductSpec
		err := rows.Scan(&spec.ID, &spec.ProductID, &spec.Name, &spec.Options, &spec.SortOrder)
		if err != nil {
			return nil, err
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func (r *ProductRepository) DeleteSpecs(productID int64) error {
	_, err := r.db.Exec(`DELETE FROM product_specs WHERE product_id = ?`, productID)
	return err
}

func (r *ProductRepository) CreateSKU(sku *model.ProductSKU) error {
	_, err := r.db.Exec(`INSERT INTO product_skus (product_id, sku, spec_values, price, original_price, stock, sold, image, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sku.ProductID, sku.SKU, sku.SpecValues, sku.Price, sku.OriginalPrice, sku.Stock, sku.Sold, sku.Image, sku.Status)
	return err
}

func (r *ProductRepository) GetSKUs(productID int64) ([]model.ProductSKU, error) {
	rows, err := r.db.Query(`SELECT id, product_id, sku, spec_values, price, original_price, stock, sold, image, status FROM product_skus WHERE product_id = ?`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skus := []model.ProductSKU{}
	for rows.Next() {
		var sku model.ProductSKU
		err := rows.Scan(&sku.ID, &sku.ProductID, &sku.SKU, &sku.SpecValues, &sku.Price, &sku.OriginalPrice, &sku.Stock, &sku.Sold, &sku.Image, &sku.Status)
		if err != nil {
			return nil, err
		}
		skus = append(skus, sku)
	}
	return skus, nil
}

func (r *ProductRepository) GetSKUByID(id int64) (*model.ProductSKU, error) {
	sku := &model.ProductSKU{}
	err := r.db.QueryRow(`SELECT id, product_id, sku, spec_values, price, original_price, stock, sold, image, status FROM product_skus WHERE id = ?`, id).
		Scan(&sku.ID, &sku.ProductID, &sku.SKU, &sku.SpecValues, &sku.Price, &sku.OriginalPrice, &sku.Stock, &sku.Sold, &sku.Image, &sku.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return sku, nil
}

func (r *ProductRepository) DeleteSKUs(productID int64) error {
	_, err := r.db.Exec(`DELETE FROM product_skus WHERE product_id = ?`, productID)
	return err
}

func (r *ProductRepository) UpdateSKUStock(skuID int64, delta int) error {
	_, err := r.db.Exec(`UPDATE product_skus SET stock = stock + ? WHERE id = ?`, delta, skuID)
	return err
}

func (r *ProductRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM products WHERE status = 1`).Scan(&count)
	return count, err
}
