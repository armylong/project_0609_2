package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(cat *model.Category) error {
	_, err := r.db.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		cat.Name, cat.ParentID, cat.Level, cat.Icon, cat.SortOrder, cat.IsNav, cat.Status)
	return err
}

func (r *CategoryRepository) GetByID(id int64) (*model.Category, error) {
	cat := &model.Category{}
	err := r.db.QueryRow(`SELECT id, name, parent_id, level, icon, sort_order, is_nav, status, created_at, updated_at FROM categories WHERE id = ?`, id).
		Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.Level, &cat.Icon, &cat.SortOrder, &cat.IsNav, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return cat, nil
}

func (r *CategoryRepository) Update(cat *model.Category) error {
	_, err := r.db.Exec(`UPDATE categories SET name=?, icon=?, sort_order=?, is_nav=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		cat.Name, cat.Icon, cat.SortOrder, cat.IsNav, cat.Status, cat.ID)
	return err
}

func (r *CategoryRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM categories WHERE id=?`, id)
	return err
}

func (r *CategoryRepository) List(parentID *int64) ([]*model.Category, error) {
	query := `SELECT id, name, parent_id, level, icon, sort_order, is_nav, status, created_at, updated_at FROM categories WHERE status = 1`
	args := []interface{}{}
	if parentID != nil {
		query += ` AND parent_id = ?`
		args = append(args, *parentID)
	}
	query += ` ORDER BY sort_order ASC, id ASC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cats := []*model.Category{}
	for rows.Next() {
		cat := &model.Category{}
		err := rows.Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.Level, &cat.Icon, &cat.SortOrder, &cat.IsNav, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt)
		if err != nil {
			return nil, err
		}
		cats = append(cats, cat)
	}
	return cats, nil
}

func (r *CategoryRepository) GetAll() ([]*model.Category, error) {
	rows, err := r.db.Query(`SELECT id, name, parent_id, level, icon, sort_order, is_nav, status, created_at, updated_at FROM categories ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cats := []*model.Category{}
	for rows.Next() {
		cat := &model.Category{}
		err := rows.Scan(&cat.ID, &cat.Name, &cat.ParentID, &cat.Level, &cat.Icon, &cat.SortOrder, &cat.IsNav, &cat.Status, &cat.CreatedAt, &cat.UpdatedAt)
		if err != nil {
			return nil, err
		}
		cats = append(cats, cat)
	}
	return cats, nil
}

func (r *CategoryRepository) HasChildren(parentID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM categories WHERE parent_id = ?`, parentID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *CategoryRepository) HasProducts(categoryID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM products WHERE category_id = ?`, categoryID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

type BrandRepository struct {
	db *sql.DB
}

func NewBrandRepository(db *sql.DB) *BrandRepository {
	return &BrandRepository{db: db}
}

func (r *BrandRepository) Create(brand *model.Brand) error {
	_, err := r.db.Exec(`INSERT INTO brands (name, logo, description, sort_order, status) VALUES (?, ?, ?, ?, ?)`,
		brand.Name, brand.Logo, brand.Description, brand.SortOrder, brand.Status)
	return err
}

func (r *BrandRepository) GetByID(id int64) (*model.Brand, error) {
	brand := &model.Brand{}
	err := r.db.QueryRow(`SELECT id, name, logo, description, sort_order, status, created_at, updated_at FROM brands WHERE id = ?`, id).
		Scan(&brand.ID, &brand.Name, &brand.Logo, &brand.Description, &brand.SortOrder, &brand.Status, &brand.CreatedAt, &brand.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return brand, nil
}

func (r *BrandRepository) Update(brand *model.Brand) error {
	_, err := r.db.Exec(`UPDATE brands SET name=?, logo=?, description=?, sort_order=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		brand.Name, brand.Logo, brand.Description, brand.SortOrder, brand.Status, brand.ID)
	return err
}

func (r *BrandRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM brands WHERE id=?`, id)
	return err
}

func (r *BrandRepository) List(page, perPage int, keyword string) ([]*model.Brand, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}
	if keyword != "" {
		where += " AND name LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM brands %s", where)
	if err := r.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	query := fmt.Sprintf(`SELECT id, name, logo, description, sort_order, status, created_at, updated_at FROM brands %s ORDER BY sort_order ASC, id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	brands := []*model.Brand{}
	for rows.Next() {
		brand := &model.Brand{}
		err := rows.Scan(&brand.ID, &brand.Name, &brand.Logo, &brand.Description, &brand.SortOrder, &brand.Status, &brand.CreatedAt, &brand.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		brands = append(brands, brand)
	}
	return brands, total, nil
}

func (r *BrandRepository) GetAll() ([]*model.Brand, error) {
	rows, err := r.db.Query(`SELECT id, name, logo, description, sort_order, status, created_at, updated_at FROM brands WHERE status = 1 ORDER BY sort_order ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	brands := []*model.Brand{}
	for rows.Next() {
		brand := &model.Brand{}
		err := rows.Scan(&brand.ID, &brand.Name, &brand.Logo, &brand.Description, &brand.SortOrder, &brand.Status, &brand.CreatedAt, &brand.UpdatedAt)
		if err != nil {
			return nil, err
		}
		brands = append(brands, brand)
	}
	return brands, nil
}
