package db

import (
	"context"
	"erc20-listener/env"
	"fmt"
	"time"

	"gorm.io/driver/sqlite"
	_ "gorm.io/driver/sqlite" // SQLite driver
	"gorm.io/gorm"
)

var db *gorm.DB

type Config struct {
	Driver          string
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string // Postgres only
	Path            string // For SQLite
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func LoadConfigFromEnv() Config {
	return Config{
		Driver:          env.GetEnv("DB_DRIVER", "postgres"),
		Host:            env.GetEnv("DB_HOST", "127.0.0.1"),
		Port:            env.GetEnv("DB_PORT", "5432"),
		User:            env.GetEnv("DB_USER", "postgres"),
		Password:        env.GetEnv("DB_PASSWORD", ""),
		Name:            env.GetEnv("DB_NAME", "erc20"),
		SSLMode:         env.GetEnv("DB_SSLMODE", "disable"),
		Path:            env.GetEnv("DB_PATH", "./erc20.db"),
		MaxOpenConns:    mustAtoi(env.GetEnv("DB_MAX_OPEN_CONNS", "20")),
		MaxIdleConns:    mustAtoi(env.GetEnv("DB_MAX_IDLE_CONNS", "5")),
		ConnMaxLifetime: mustParseDuration(env.GetEnv("DB_CONN_MAX_LIFETIME", "30m")),
	}

}

func buildDialector(cfg Config) (gorm.Dialector, string) {
	switch cfg.Driver {
	case "sqlite":
		path := cfg.Path
		if path == "" {
			path = "./erc20.db"
		}
		dsn := fmt.Sprintf("file:%s?cache=shared&_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=on&mode=rwc", path)
		return sqlite.Open(dsn), "sqlite"
	default:
		panic("unsupported DB_DRIVER: " + cfg.Driver)
	}
}

func Open(ctx context.Context, cfg Config) (*gorm.DB, error) {
	dialector, driverName := buildDialector(cfg)
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if driverName == "sqlite" {
		// SQLite 特殊设置
		sqlDB.SetMaxOpenConns(1) // SQLite 适合单连接
		sqlDB.SetMaxIdleConns(1)
	} else {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(cctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return db, nil
}

// --- helpers ---

func mustAtoi(s string) int {
	var n int
	fmt.Sscan(s, &n)
	return n
}

func mustParseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 30 * time.Minute
	}
	return d
}
