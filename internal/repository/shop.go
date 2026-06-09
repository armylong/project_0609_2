package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type ShopRepository struct {
	db *sql.DB
}

func NewShopRepository(db *sql.DB) *ShopRepository {
	return &ShopRepository{db: db}
}

func (r *ShopRepository) Create(shop *model.Shop) error {
	_, err := r.db.Exec(`INSERT INTO shops (name, owner_id, logo, description, notice, status, level) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		shop.Name, shop.OwnerID, shop.Logo, shop.Description, shop.Notice, shop.Status, shop.Level)
	return err
}

func (r *ShopRepository) GetByID(id int64) (*model.Shop, error) {
	shop := &model.Shop{}
	err := r.db.QueryRow(`SELECT id, name, owner_id, logo, description, notice, status, level, rating, created_at, updated_at FROM shops WHERE id = ?`, id).
		Scan(&shop.ID, &shop.Name, &shop.OwnerID, &shop.Logo, &shop.Description, &shop.Notice, &shop.Status, &shop.Level, &shop.Rating, &shop.CreatedAt, &shop.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return shop, nil
}

func (r *ShopRepository) GetByOwnerID(ownerID int64) (*model.Shop, error) {
	shop := &model.Shop{}
	err := r.db.QueryRow(`SELECT id, name, owner_id, logo, description, notice, status, level, rating, created_at, updated_at FROM shops WHERE owner_id = ?`, ownerID).
		Scan(&shop.ID, &shop.Name, &shop.OwnerID, &shop.Logo, &shop.Description, &shop.Notice, &shop.Status, &shop.Level, &shop.Rating, &shop.CreatedAt, &shop.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return shop, nil
}

func (r *ShopRepository) Update(shop *model.Shop) error {
	_, err := r.db.Exec(`UPDATE shops SET name=?, logo=?, description=?, notice=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		shop.Name, shop.Logo, shop.Description, shop.Notice, shop.Status, shop.ID)
	return err
}

func (r *ShopRepository) List(req *model.ShopListRequest) ([]*model.Shop, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}
	if req.Keyword != "" {
		where += " AND name LIKE ?"
		args = append(args, "%"+req.Keyword+"%")
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM shops %s", where)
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

	query := fmt.Sprintf(`SELECT id, name, owner_id, logo, description, notice, status, level, rating, created_at, updated_at FROM shops %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	shops := []*model.Shop{}
	for rows.Next() {
		shop := &model.Shop{}
		err := rows.Scan(&shop.ID, &shop.Name, &shop.OwnerID, &shop.Logo, &shop.Description, &shop.Notice, &shop.Status, &shop.Level, &shop.Rating, &shop.CreatedAt, &shop.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		shops = append(shops, shop)
	}
	return shops, total, nil
}
