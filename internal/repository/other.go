package repository

import (
	"database/sql"
	"fmt"

	"ecommerce-platform_zzl/internal/model"
)

type ReviewRepository struct {
	db *sql.DB
}

func NewReviewRepository(db *sql.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) Create(review *model.ProductReview) error {
	_, err := r.db.Exec(`INSERT INTO product_reviews (user_id, order_id, product_id, sku_id, rating, content, images, is_anonymous, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		review.UserID, review.OrderID, review.ProductID, review.SKUID, review.Rating, review.Content, review.Images, review.IsAnonymous, review.Status)
	return err
}

func (r *ReviewRepository) GetByID(id int64) (*model.ProductReview, error) {
	review := &model.ProductReview{}
	err := r.db.QueryRow(`SELECT id, user_id, order_id, product_id, sku_id, rating, content, images, is_anonymous, reply, replied_at, status, created_at, updated_at FROM product_reviews WHERE id = ?`, id).
		Scan(&review.ID, &review.UserID, &review.OrderID, &review.ProductID, &review.SKUID, &review.Rating, &review.Content, &review.Images, &review.IsAnonymous, &review.Reply, &review.RepliedAt, &review.Status, &review.CreatedAt, &review.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return review, nil
}

func (r *ReviewRepository) Reply(id int64, reply string) error {
	_, err := r.db.Exec(`UPDATE product_reviews SET reply = ?, replied_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, reply, id)
	return err
}

func (r *ReviewRepository) List(req *model.ReviewListRequest) ([]*model.ProductReview, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.ProductID != nil {
		where += " AND product_id = ?"
		args = append(args, *req.ProductID)
	}
	if req.UserID != nil {
		where += " AND user_id = ?"
		args = append(args, *req.UserID)
	}
	if req.Rating != nil {
		where += " AND rating = ?"
		args = append(args, *req.Rating)
	}
	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	} else {
		where += " AND status = 1"
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM product_reviews %s", where)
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

	query := fmt.Sprintf(`SELECT id, user_id, order_id, product_id, sku_id, rating, content, images, is_anonymous, reply, replied_at, status, created_at, updated_at FROM product_reviews %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	reviews := []*model.ProductReview{}
	for rows.Next() {
		review := &model.ProductReview{}
		err := rows.Scan(&review.ID, &review.UserID, &review.OrderID, &review.ProductID, &review.SKUID, &review.Rating, &review.Content, &review.Images, &review.IsAnonymous, &review.Reply, &review.RepliedAt, &review.Status, &review.CreatedAt, &review.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, review)
	}
	return reviews, total, nil
}

func (r *ReviewRepository) HasReviewed(userID, orderID, productID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM product_reviews WHERE user_id = ? AND order_id = ? AND product_id = ?`, userID, orderID, productID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

type FavoriteRepository struct {
	db *sql.DB
}

func NewFavoriteRepository(db *sql.DB) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

func (r *FavoriteRepository) Add(userID, productID int64) error {
	_, err := r.db.Exec(`INSERT OR IGNORE INTO favorites (user_id, product_id) VALUES (?, ?)`, userID, productID)
	return err
}

func (r *FavoriteRepository) Remove(userID, productID int64) error {
	_, err := r.db.Exec(`DELETE FROM favorites WHERE user_id = ? AND product_id = ?`, userID, productID)
	return err
}

func (r *FavoriteRepository) IsFavorite(userID, productID int64) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id = ? AND product_id = ?`, userID, productID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *FavoriteRepository) List(userID int64, page, perPage int) ([]*model.Favorite, int64, error) {
	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM favorites WHERE user_id = ?`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	rows, err := r.db.Query(`SELECT f.id, f.user_id, f.product_id, f.created_at, p.id, p.name, p.main_image, p.price, p.original_price, p.stock, p.sold, p.status FROM favorites f LEFT JOIN products p ON f.product_id = p.id WHERE f.user_id = ? ORDER BY f.id DESC LIMIT ? OFFSET ?`, userID, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	favorites := []*model.Favorite{}
	for rows.Next() {
		fav := &model.Favorite{Product: &model.Product{}}
		err := rows.Scan(&fav.ID, &fav.UserID, &fav.ProductID, &fav.CreatedAt, &fav.Product.ID, &fav.Product.Name, &fav.Product.MainImage, &fav.Product.Price, &fav.Product.OriginalPrice, &fav.Product.Stock, &fav.Product.Sold, &fav.Product.Status)
		if err != nil {
			return nil, 0, err
		}
		favorites = append(favorites, fav)
	}
	return favorites, total, nil
}

type BannerRepository struct {
	db *sql.DB
}

func NewBannerRepository(db *sql.DB) *BannerRepository {
	return &BannerRepository{db: db}
}

func (r *BannerRepository) Create(banner *model.Banner) error {
	_, err := r.db.Exec(`INSERT INTO banners (title, image, link, link_type, sort_order, status, start_time, end_time) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		banner.Title, banner.Image, banner.Link, banner.LinkType, banner.SortOrder, banner.Status, banner.StartTime, banner.EndTime)
	return err
}

func (r *BannerRepository) GetByID(id int64) (*model.Banner, error) {
	banner := &model.Banner{}
	err := r.db.QueryRow(`SELECT id, title, image, link, link_type, sort_order, status, start_time, end_time, created_at, updated_at FROM banners WHERE id = ?`, id).
		Scan(&banner.ID, &banner.Title, &banner.Image, &banner.Link, &banner.LinkType, &banner.SortOrder, &banner.Status, &banner.StartTime, &banner.EndTime, &banner.CreatedAt, &banner.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return banner, nil
}

func (r *BannerRepository) Update(banner *model.Banner) error {
	_, err := r.db.Exec(`UPDATE banners SET title=?, image=?, link=?, link_type=?, sort_order=?, status=?, start_time=?, end_time=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		banner.Title, banner.Image, banner.Link, banner.LinkType, banner.SortOrder, banner.Status, banner.StartTime, banner.EndTime, banner.ID)
	return err
}

func (r *BannerRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM banners WHERE id=?`, id)
	return err
}

func (r *BannerRepository) ListActive() ([]*model.Banner, error) {
	rows, err := r.db.Query(`SELECT id, title, image, link, link_type, sort_order, status, start_time, end_time, created_at, updated_at FROM banners WHERE status = 1 AND (start_time IS NULL OR start_time <= CURRENT_TIMESTAMP) AND (end_time IS NULL OR end_time >= CURRENT_TIMESTAMP) ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	banners := []*model.Banner{}
	for rows.Next() {
		banner := &model.Banner{}
		err := rows.Scan(&banner.ID, &banner.Title, &banner.Image, &banner.Link, &banner.LinkType, &banner.SortOrder, &banner.Status, &banner.StartTime, &banner.EndTime, &banner.CreatedAt, &banner.UpdatedAt)
		if err != nil {
			return nil, err
		}
		banners = append(banners, banner)
	}
	return banners, nil
}

func (r *BannerRepository) List(page, perPage int) ([]*model.Banner, int64, error) {
	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM banners`).Scan(&total); err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	rows, err := r.db.Query(`SELECT id, title, image, link, link_type, sort_order, status, start_time, end_time, created_at, updated_at FROM banners ORDER BY sort_order ASC, id DESC LIMIT ? OFFSET ?`, perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	banners := []*model.Banner{}
	for rows.Next() {
		banner := &model.Banner{}
		err := rows.Scan(&banner.ID, &banner.Title, &banner.Image, &banner.Link, &banner.LinkType, &banner.SortOrder, &banner.Status, &banner.StartTime, &banner.EndTime, &banner.CreatedAt, &banner.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		banners = append(banners, banner)
	}
	return banners, total, nil
}

type RefundRepository struct {
	db *sql.DB
}

func NewRefundRepository(db *sql.DB) *RefundRepository {
	return &RefundRepository{db: db}
}

func (r *RefundRepository) Create(refund *model.RefundRequest) error {
	_, err := r.db.Exec(`INSERT INTO refund_requests (order_id, user_id, type, reason, description, images, amount, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		refund.OrderID, refund.UserID, refund.Type, refund.Reason, refund.Description, refund.Images, refund.Amount, refund.Status)
	return err
}

func (r *RefundRepository) GetByID(id int64) (*model.RefundRequest, error) {
	refund := &model.RefundRequest{}
	err := r.db.QueryRow(`SELECT id, order_id, user_id, type, reason, description, images, amount, status, admin_remark, processed_at, created_at, updated_at FROM refund_requests WHERE id = ?`, id).
		Scan(&refund.ID, &refund.OrderID, &refund.UserID, &refund.Type, &refund.Reason, &refund.Description, &refund.Images, &refund.Amount, &refund.Status, &refund.AdminRemark, &refund.ProcessedAt, &refund.CreatedAt, &refund.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return refund, nil
}

func (r *RefundRepository) Process(id int64, status int, adminRemark string) error {
	_, err := r.db.Exec(`UPDATE refund_requests SET status = ?, admin_remark = ?, processed_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, status, adminRemark, id)
	return err
}

func (r *RefundRepository) List(req *model.RefundListRequest) ([]*model.RefundRequest, int64, error) {
	where := "WHERE 1=1"
	args := []interface{}{}

	if req.Status != nil {
		where += " AND status = ?"
		args = append(args, *req.Status)
	}
	if req.OrderID != nil {
		where += " AND order_id = ?"
		args = append(args, *req.OrderID)
	}
	if req.UserID != nil {
		where += " AND user_id = ?"
		args = append(args, *req.UserID)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM refund_requests %s", where)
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

	query := fmt.Sprintf(`SELECT id, order_id, user_id, type, reason, description, images, amount, status, admin_remark, processed_at, created_at, updated_at FROM refund_requests %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	refunds := []*model.RefundRequest{}
	for rows.Next() {
		refund := &model.RefundRequest{}
		err := rows.Scan(&refund.ID, &refund.OrderID, &refund.UserID, &refund.Type, &refund.Reason, &refund.Description, &refund.Images, &refund.Amount, &refund.Status, &refund.AdminRemark, &refund.ProcessedAt, &refund.CreatedAt, &refund.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		refunds = append(refunds, refund)
	}
	return refunds, total, nil
}

func (r *RefundRepository) CountPending() (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM refund_requests WHERE status = 0`).Scan(&count)
	return count, err
}

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(notification *model.Notification) error {
	_, err := r.db.Exec(`INSERT INTO notifications (user_id, title, content, type) VALUES (?, ?, ?, ?)`,
		notification.UserID, notification.Title, notification.Content, notification.Type)
	return err
}

func (r *NotificationRepository) ListByUser(userID int64, req *model.NotificationListRequest) ([]*model.Notification, int64, error) {
	where := "WHERE user_id = ?"
	args := []interface{}{userID}

	if req.Type != "" {
		where += " AND type = ?"
		args = append(args, req.Type)
	}
	if req.IsRead != nil {
		where += " AND is_read = ?"
		args = append(args, *req.IsRead)
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM notifications %s", where)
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

	query := fmt.Sprintf(`SELECT id, user_id, title, content, type, is_read, created_at FROM notifications %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	notifs := []*model.Notification{}
	for rows.Next() {
		n := &model.Notification{}
		err := rows.Scan(&n.ID, &n.UserID, &n.Title, &n.Content, &n.Type, &n.IsRead, &n.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		notifs = append(notifs, n)
	}
	return notifs, total, nil
}

func (r *NotificationRepository) MarkRead(id, userID int64) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *NotificationRepository) MarkAllRead(userID int64) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0`, userID)
	return err
}

func (r *NotificationRepository) CountUnread(userID int64) (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`, userID).Scan(&count)
	return count, err
}

type SearchHistoryRepository struct {
	db *sql.DB
}

func NewSearchHistoryRepository(db *sql.DB) *SearchHistoryRepository {
	return &SearchHistoryRepository{db: db}
}

func (r *SearchHistoryRepository) Add(userID int64, keyword string) error {
	_, err := r.db.Exec(`INSERT INTO search_history (user_id, keyword) VALUES (?, ?)`, userID, keyword)
	return err
}

func (r *SearchHistoryRepository) ListByUser(userID int64, limit int) ([]*model.SearchHistory, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.Query(`SELECT id, user_id, keyword, created_at FROM search_history WHERE user_id = ? ORDER BY created_at DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	histories := []*model.SearchHistory{}
	for rows.Next() {
		h := &model.SearchHistory{}
		err := rows.Scan(&h.ID, &h.UserID, &h.Keyword, &h.CreatedAt)
		if err != nil {
			return nil, err
		}
		histories = append(histories, h)
	}
	return histories, nil
}

func (r *SearchHistoryRepository) ClearByUser(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM search_history WHERE user_id = ?`, userID)
	return err
}

func (r *SearchHistoryRepository) GetHotKeywords(limit int) ([]string, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.Query(`SELECT keyword, COUNT(*) as cnt FROM search_history GROUP BY keyword ORDER BY cnt DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keywords := []string{}
	for rows.Next() {
		var kw string
		var cnt int
		err := rows.Scan(&kw, &cnt)
		if err != nil {
			return nil, err
		}
		keywords = append(keywords, kw)
	}
	return keywords, nil
}

type PromotionRepository struct {
	db *sql.DB
}

func NewPromotionRepository(db *sql.DB) *PromotionRepository {
	return &PromotionRepository{db: db}
}

func (r *PromotionRepository) Create(promotion *model.Promotion) error {
	_, err := r.db.Exec(`INSERT INTO promotions (name, type, description, banner, start_time, end_time, rules, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		promotion.Name, promotion.Type, promotion.Description, promotion.Banner, promotion.StartTime, promotion.EndTime, promotion.Rules, promotion.Status)
	return err
}

func (r *PromotionRepository) GetByID(id int64) (*model.Promotion, error) {
	p := &model.Promotion{}
	err := r.db.QueryRow(`SELECT id, name, type, description, banner, start_time, end_time, rules, status, created_at, updated_at FROM promotions WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Type, &p.Description, &p.Banner, &p.StartTime, &p.EndTime, &p.Rules, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PromotionRepository) Update(promotion *model.Promotion) error {
	_, err := r.db.Exec(`UPDATE promotions SET name=?, type=?, description=?, banner=?, start_time=?, end_time=?, rules=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		promotion.Name, promotion.Type, promotion.Description, promotion.Banner, promotion.StartTime, promotion.EndTime, promotion.Rules, promotion.Status, promotion.ID)
	return err
}

func (r *PromotionRepository) List(req *model.PromotionListRequest) ([]*model.Promotion, int64, error) {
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
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM promotions %s", where)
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

	query := fmt.Sprintf(`SELECT id, name, type, description, banner, start_time, end_time, rules, status, created_at, updated_at FROM promotions %s ORDER BY id DESC LIMIT ? OFFSET ?`, where)
	args = append(args, perPage, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	promotions := []*model.Promotion{}
	for rows.Next() {
		p := &model.Promotion{}
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Description, &p.Banner, &p.StartTime, &p.EndTime, &p.Rules, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		promotions = append(promotions, p)
	}
	return promotions, total, nil
}

func (r *PromotionRepository) ListActive() ([]*model.Promotion, error) {
	rows, err := r.db.Query(`SELECT id, name, type, description, banner, start_time, end_time, rules, status, created_at, updated_at FROM promotions WHERE status = 1 AND start_time <= CURRENT_TIMESTAMP AND end_time >= CURRENT_TIMESTAMP ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	promotions := []*model.Promotion{}
	for rows.Next() {
		p := &model.Promotion{}
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Description, &p.Banner, &p.StartTime, &p.EndTime, &p.Rules, &p.Status, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, nil
}
