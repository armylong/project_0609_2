package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"ecommerce-platform_zzl/config"
)

var db *sql.DB

type Migration struct {
	Version int
	Up      string
}

var migrations []Migration

func RegisterMigration(version int, up string) {
	migrations = append(migrations, Migration{Version: version, Up: up})
}

func InitDB(cfg *config.Config) (*sql.DB, error) {
	dir := filepath.Dir(cfg.Database.DSN)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	var err error
	db, err = sql.Open(cfg.Database.Driver, cfg.Database.DSN+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func RunMigrations(db *sql.DB) error {
	return runMigrations(db)
}

func Init(cfg *config.DatabaseConfig) (*sql.DB, error) {
	dir := filepath.Dir(cfg.DSN)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	var err error
	db, err = sql.Open(cfg.Driver, cfg.DSN+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY,
		applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", m.Version).Scan(&count)
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(m.Up); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d failed: %w", m.Version, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", m.Version); err != nil {
			tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		log.Printf("Migration %d applied successfully", m.Version)
	}

	return seedData(db)
}

func seedData(db *sql.DB) error {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	log.Println("Seeding initial data...")

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`INSERT INTO users (username, password, nickname, email, role, status) VALUES ('admin', 'c19fe09fd4bfcaaa2dd55a8b63ec2d532f61743bc412e12106b38289de93c3f5', '系统管理员', 'admin@ecommerce.com', 'admin', 1)`)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('手机数码', 0, 1, '📱', 1, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('电脑办公', 0, 1, '💻', 2, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('家用电器', 0, 1, '🏠', 3, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('服饰鞋包', 0, 1, '👗', 4, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('食品生鲜', 0, 1, '🍎', 5, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('美妆护肤', 0, 1, '💄', 6, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('运动户外', 0, 1, '⚽', 7, 1, 1)`)
	if err != nil {
		return err
	}
	_, err = tx.Exec(`INSERT INTO categories (name, parent_id, level, icon, sort_order, is_nav, status) VALUES ('图书文具', 0, 1, '📚', 8, 1, 1)`)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`INSERT INTO shops (name, owner_id, description, status, level) VALUES ('官方旗舰店', 1, '平台官方自营店铺', 2, 5)`)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func Close() {
	if db != nil {
		db.Close()
	}
}

func GetDB() *sql.DB {
	return db
}
