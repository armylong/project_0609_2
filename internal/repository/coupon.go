package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type CouponRepository struct {
	db *sql.DB
}

func NewCouponRepository(db *sql.DB) *CouponRepository {
	return &CouponRepository{db: db}
}

func (r *CouponRepository) Create(coupon *model.Coupon) error {
	_, err := r.db.Exec(`INSERT INTO coupons (name, type, value, min_amount, max_discount, total_count, used_count, per_limit, start_time, end_time, scope, scope_value, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		coupon.Name, coupon.Type, coupon.Value, coupon.MinAmount, coupon.MaxDiscount, coupon.TotalCount, coupon.UsedCount, coupon.PerLimit, coupon.StartTime, coupon.EndTime, coupon.Scope, coupon.ScopeValue, coupon.Status)
	return err
}

func (r *CouponRepository) GetByID(id int64) (*model.Coupon, error) {
	coupon := &model.Coupon{}
	err := r.db.QueryRow(`SELECT id, name, type, value, min_amount, max_discount, total_count, used_count, per_limit, start_time, end_time, scope, scope_value, status, created_at, updated_at FROM coupons WHERE id = ?`, id).
		Scan(&coupon.ID, &coupon.Name, &coupon.Type, &coupon.Value, &coupon.MinAmount, &coupon.MaxDiscount, &coupon.TotalCount, &coupon.UsedCount, &coupon.PerLimit, &coupon.StartTime, &coupon.EndTime, &coupon.Scope, &coupon.ScopeValue, &coupon.Status, &coupon.CreatedAt, &coupon.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return coupon, nil
}

func (r *CouponRepository) Update(coupon *model.Coupon) error {
	_, err := r.db.Exec(`UPDATE coupons SET name=?, type=?, value=?, min_amount=?, max_discount=?, total_count=?, per_limit=?, start_time=?, end_time=?, scope=?, scope_value=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		coupon.Name, coupon.Type, coupon.Value, coupon.MinAmount, coupon.MaxDiscount, coupon.TotalCount, coupon.PerLimit, coupon.StartTime, coupon.EndTime, coupon.Scope, coupon.ScopeValue, coupon.Status, coupon.ID)
	return err
}

func (r *CouponRepository) IncrementUsed(id int64) error {
	_, err := r.db.Exec(`UPDATE coupons SET used_count = used_count + 1 WHERE id = ? AND used_count < total_count`, id)
	return err
}

func (r *CouponRepository) List(req *model.CouponListRequest) ([]*model.Coupon, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}
	if req.Type != nil {
		where += " AND type = ?"
		args = append(args, *req.Type)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM coupons %s", where)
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

	query := fmt.Sprintf(`SELECT id, name, type, value, min_amount, max_discount, total_count, used_count, per_limit, start_time, end_time, scope, scope_value, status, created_at, updated_at FROM coupons %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	coupons := []*model.Coupon{}
	for rows.Next() {
		coupon := &model.Coupon{}
		err := rows.Scan(&coupon.ID, &coupon.Name, &coupon.Type, &coupon.Value, &coupon.MinAmount, &coupon.MaxDiscount, &coupon.TotalCount, &coupon.UsedCount, &coupon.PerLimit, &coupon.StartTime, &coupon.EndTime, &coupon.Scope, &coupon.ScopeValue, &coupon.Status, &coupon.CreatedAt, &coupon.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		coupons = append(coupons, coupon)
	}
	return coupons, total, nil
}

func (r *CouponRepository) ListAvailable() ([]*model.Coupon, error) {
	rows, err := r.db.Query(`SELECT id, name, type, value, min_amount, max_discount, total_count, used_count, per_limit, start_time, end_time, scope, scope_value, status, created_at, updated_at FROM coupons WHERE status = 1 AND used_count < total_count AND start_time <= CURRENT_TIMESTAMP AND end_time >= CURRENT_TIMESTAMP ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	coupons := []*model.Coupon{}
	for rows.Next() {
		coupon := &model.Coupon{}
		err := rows.Scan(&coupon.ID, &coupon.Name, &coupon.Type, &coupon.Value, &coupon.MinAmount, &coupon.MaxDiscount, &coupon.TotalCount, &coupon.UsedCount, &coupon.PerLimit, &coupon.StartTime, &coupon.EndTime, &coupon.Scope, &coupon.ScopeValue, &coupon.Status, &coupon.CreatedAt, &coupon.UpdatedAt)
		if err != nil {
			return nil, err
		}
		coupons = append(coupons, coupon)
	}
	return coupons, nil
}

func (r *CouponRepository) CreateUserCoupon(uc *model.UserCoupon) error {
	_, err := r.db.Exec(`INSERT INTO user_coupons (user_id, coupon_id, status) VALUES (?, ?, ?)`, uc.UserID, uc.CouponID, uc.Status)
	return err
}

func (r *CouponRepository) GetUserCoupon(userID, couponID int64) (*model.UserCoupon, error) {
	uc := &model.UserCoupon{}
	err := r.db.QueryRow(`SELECT id, user_id, coupon_id, order_id, status, used_at, created_at FROM user_coupons WHERE user_id = ? AND coupon_id = ?`, userID, couponID).
		Scan(&uc.ID, &uc.UserID, &uc.CouponID, &uc.OrderID, &uc.Status, &uc.UsedAt, &uc.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return uc, nil
}

func (r *CouponRepository) CountUserCoupon(userID, couponID int64) (int, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM user_coupons WHERE user_id = ? AND coupon_id = ?`, userID, couponID).Scan(&count)
	return count, err
}

func (r *CouponRepository) UseUserCoupon(id int64, orderID int64) error {
	_, err := r.db.Exec(`UPDATE user_coupons SET status = 1, order_id = ?, used_at = CURRENT_TIMESTAMP WHERE id = ?`, orderID, id)
	return err
}

func (r *CouponRepository) ListUserCoupons(userID int64, status int) ([]*model.UserCoupon, error) {
	query := `SELECT uc.id, uc.user_id, uc.coupon_id, uc.order_id, uc.status, uc.used_at, uc.created_at, c.id, c.name, c.type, c.value, c.min_amount, c.max_discount, c.start_time, c.end_time, c.scope, c.scope_value FROM user_coupons uc JOIN coupons c ON uc.coupon_id = c.id WHERE uc.user_id = ?`
	args := []interface{}{userID}
	if status >= 0 {
		query += ` AND uc.status = ?`
		args = append(args, status)
	}
	query += ` ORDER BY uc.id DESC`

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ucs := []*model.UserCoupon{}
	for rows.Next() {
		uc := &model.UserCoupon{Coupon: &model.Coupon{}}
		err := rows.Scan(&uc.ID, &uc.UserID, &uc.CouponID, &uc.OrderID, &uc.Status, &uc.UsedAt, &uc.CreatedAt, &uc.Coupon.ID, &uc.Coupon.Name, &uc.Coupon.Type, &uc.Coupon.Value, &uc.Coupon.MinAmount, &uc.Coupon.MaxDiscount, &uc.Coupon.StartTime, &uc.Coupon.EndTime, &uc.Coupon.Scope, &uc.Coupon.ScopeValue)
		if err != nil {
			return nil, err
		}
		ucs = append(ucs, uc)
	}
	return ucs, nil
}
