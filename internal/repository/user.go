package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	_, err := r.db.Exec(`INSERT INTO users (username, password, nickname, avatar, email, phone, gender, role, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		user.Username, user.Password, user.Nickname, user.Avatar, user.Email, user.Phone, user.Gender, user.Role, user.Status)
	return err
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(`SELECT id, username, password, nickname, avatar, email, phone, gender, birthday, role, status, last_login_at, created_at, updated_at FROM users WHERE id = ?`, id).
		Scan(&user.ID, &user.Username, &user.Password, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Gender, &user.Birthday, &user.Role, &user.Status, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(`SELECT id, username, password, nickname, avatar, email, phone, gender, birthday, role, status, last_login_at, created_at, updated_at FROM users WHERE username = ?`, username).
		Scan(&user.ID, &user.Username, &user.Password, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Gender, &user.Birthday, &user.Role, &user.Status, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) Update(user *model.User) error {
	_, err := r.db.Exec(`UPDATE users SET nickname=?, avatar=?, email=?, phone=?, gender=?, birthday=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		user.Nickname, user.Avatar, user.Email, user.Phone, user.Gender, user.Birthday, user.ID)
	return err
}

func (r *UserRepository) UpdatePassword(id int64, password string) error {
	_, err := r.db.Exec(`UPDATE users SET password=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, password, id)
	return err
}

func (r *UserRepository) UpdateLastLogin(id int64) error {
	_, err := r.db.Exec(`UPDATE users SET last_login_at=CURRENT_TIMESTAMP WHERE id=?`, id)
	return err
}

func (r *UserRepository) UpdateStatus(id int64, status int) error {
	_, err := r.db.Exec(`UPDATE users SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, status, id)
	return err
}

func (r *UserRepository) List(req *model.UserListRequest) ([]*model.User, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.Role != "" {
		where += " AND role = ?"
		args = append(args, req.Role)
	}
	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}
	if req.Keyword != "" {
		where += " AND (username LIKE ? OR nickname LIKE ? OR email LIKE ?)"
		kw := "%" + req.Keyword + "%"
		args = append(args, kw, kw, kw)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM users %s", where)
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

	query := fmt.Sprintf(`SELECT id, username, nickname, avatar, email, phone, gender, birthday, role, status, last_login_at, created_at, updated_at FROM users %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []*model.User{}
	for rows.Next() {
		user := &model.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.Nickname, &user.Avatar, &user.Email, &user.Phone, &user.Gender, &user.Birthday, &user.Role, &user.Status, &user.LastLoginAt, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}
	return users, total, nil
}

func (r *UserRepository) CreateAddress(addr *model.UserAddress) error {
	_, err := r.db.Exec(`INSERT INTO user_addresses (user_id, name, phone, province, city, district, address, is_default) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		addr.UserID, addr.Name, addr.Phone, addr.Province, addr.City, addr.District, addr.Address, addr.IsDefault)
	return err
}

func (r *UserRepository) GetAddressByID(id int64) (*model.UserAddress, error) {
	addr := &model.UserAddress{}
	err := r.db.QueryRow(`SELECT id, user_id, name, phone, province, city, district, address, is_default, created_at, updated_at FROM user_addresses WHERE id = ?`, id).
		Scan(&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Address, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return addr, nil
}

func (r *UserRepository) ListAddresses(userID int64) ([]*model.UserAddress, error) {
	rows, err := r.db.Query(`SELECT id, user_id, name, phone, province, city, district, address, is_default, created_at, updated_at FROM user_addresses WHERE user_id = ? ORDER BY is_default DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addrs := []*model.UserAddress{}
	for rows.Next() {
		addr := &model.UserAddress{}
		err := rows.Scan(&addr.ID, &addr.UserID, &addr.Name, &addr.Phone, &addr.Province, &addr.City, &addr.District, &addr.Address, &addr.IsDefault, &addr.CreatedAt, &addr.UpdatedAt)
		if err != nil {
			return nil, err
		}
		addrs = append(addrs, addr)
	}
	return addrs, nil
}

func (r *UserRepository) UpdateAddress(addr *model.UserAddress) error {
	_, err := r.db.Exec(`UPDATE user_addresses SET name=?, phone=?, province=?, city=?, district=?, address=?, is_default=?, updated_at=CURRENT_TIMESTAMP WHERE id=? AND user_id=?`,
		addr.Name, addr.Phone, addr.Province, addr.City, addr.District, addr.Address, addr.IsDefault, addr.ID, addr.UserID)
	return err
}

func (r *UserRepository) DeleteAddress(id, userID int64) error {
	_, err := r.db.Exec(`DELETE FROM user_addresses WHERE id=? AND user_id=?`, id, userID)
	return err
}

func (r *UserRepository) ResetDefaultAddress(userID int64) error {
	_, err := r.db.Exec(`UPDATE user_addresses SET is_default=0 WHERE user_id=?`, userID)
	return err
}
