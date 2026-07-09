package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
	_ "github.com/lib/pq"
)

// Config holds database connection configuration
type Config struct {
	Driver   string
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
	MaxOpen  int
	MaxIdle  int
}

// DB wraps the database connection pool
type DB struct {
	*sql.DB
	config Config
}

// New creates a new database connection pool
func New(cfg Config) (*DB, error) {
	cfg.Driver = normalizeDriver(cfg.Driver)

	if cfg.Port == 0 {
		cfg.Port = defaultPort(cfg.Driver)
	}
	if cfg.SSLMode == "" {
		cfg.SSLMode = "disable"
	}
	if cfg.MaxOpen == 0 {
		cfg.MaxOpen = 25
	}
	if cfg.MaxIdle == 0 {
		cfg.MaxIdle = 5
	}

	dsn, err := buildDSN(cfg)
	if err != nil {
		return nil, err
	}

	sqlDB, err := sql.Open(cfg.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	sqlDB.SetMaxIdleConns(cfg.MaxIdle)
	sqlDB.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{
		DB:     sqlDB,
		config: cfg,
	}, nil
}

// Close closes the database connection pool
func (db *DB) Close() error {
	return db.DB.Close()
}

// Health checks the database connection health
func (db *DB) Health(ctx context.Context) error {
	return db.PingContext(ctx)
}

// GetConfig returns the current configuration
func (db *DB) GetConfig() Config {
	return db.config
}

func normalizeDriver(driver string) string {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "", "postgres", "postgresql", "pg":
		return "postgres"
	case "sqlserver", "mssql", "sql-server":
		return "sqlserver"
	default:
		return strings.ToLower(strings.TrimSpace(driver))
	}
}

func defaultPort(driver string) int {
	if driver == "sqlserver" {
		return 1433
	}
	return 5432
}

func buildDSN(cfg Config) (string, error) {
	switch cfg.Driver {
	case "postgres":
		return fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode,
		), nil
	case "sqlserver":
		query := url.Values{}
		query.Set("database", cfg.Database)
		query.Set("encrypt", sqlServerEncryptMode(cfg.SSLMode))

		u := &url.URL{
			Scheme:   "sqlserver",
			User:     url.UserPassword(cfg.User, cfg.Password),
			Host:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			RawQuery: query.Encode(),
		}
		return u.String(), nil
	default:
		return "", fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}
}

func sqlServerEncryptMode(sslMode string) string {
	switch strings.ToLower(strings.TrimSpace(sslMode)) {
	case "disable", "false", "off", "no":
		return "disable"
	case "require", "true", "on", "yes":
		return "true"
	default:
		return sslMode
	}
}
