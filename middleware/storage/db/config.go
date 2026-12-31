package db

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lazygophers/utils/app"
)

const (
	Sqlite     = "sqlite"
	MySQL      = "mysql"
	Postgres   = "postgres"
	ClickHouse = "clickhouse"
	TiDB       = "tidb"
	GaussDB    = "gaussdb"
)

type Config struct {
	// Database type, support sqlite, sqlite-cgo, mysql, postgres, clickhouse, tidb, gaussdb, default sqlite
	// sqlite: sqlite|sqlite3 (pure Go, no CGO, no encryption support)
	// sqlite-cgo: sqlite-cgo (with CGO, supports encryption via SQLCipher)
	// mysql: mysql
	// postgres: postgres|pg|postgresql|pgsql
	// clickhouse: clickhouse|ch
	// tidb: tidb (MySQL-compatible)
	// gaussdb: gaussdb (PostgreSQL-compatible)
	Type string `yaml:"type,omitempty" json:"type,omitempty" env:"DATABASE_TYPE"`

	// Database debug, default false
	Debug bool `yaml:"debug,omitempty" json:"debug,omitempty" env:"DATABASE_DEBUG"`

	// Mock mode, if true, use mock database for testing, default false
	Mock bool `yaml:"mock,omitempty" json:"mock,omitempty" env:"DATABASE_MOCK"`

	// Database address
	// sqlite: full filepath, default exec path
	// mysql: database address, default 127.0.0.1
	// postgres: database address, default 127.0.0.1
	// clickhouse: database address, default 127.0.0.1
	// tidb: database address, default 127.0.0.1
	// gaussdb: database address, default 127.0.0.1
	Address string `yaml:"address,omitempty" json:"address,omitempty" env:"DATABASE_ADDRESS"`

	// Database port
	// sqlite: empty
	// mysql: database port, default 3306
	// postgres: database port, default 5432
	// clickhouse: database port, default 9000 (native) or 8123 (http)
	// tidb: database port, default 4000
	// gaussdb: database port, default 5432
	Port int `yaml:"port,omitempty" json:"port,omitempty" env:"DATABASE_PORT"`

	// Database name
	// sqlite: database file name, default ice.db
	// mysql: database name, default ice
	// postgres: database name, default ice
	// clickhouse: database name, default default
	// tidb: database name, default ice
	// gaussdb: database name, default ice
	Name string `yaml:"name,omitempty" json:"name,omitempty" env:"DATABASE_NAME"`

	// Database username
	// sqlite: empty
	// mysql: database username
	// postgres: database username
	// sqlserver: database username
	Username string `yaml:"username,omitempty" json:"username,omitempty" env:"DATABASE_USERNAME"`

	// Database password
	// sqlite: not supported (use sqlite-cgo for encryption)
	// sqlite-cgo: SQLCipher encryption key
	// mysql: database password
	// postgres: database password
	// sqlserver: database password
	Password string `yaml:"password,omitempty" json:"password,omitempty" env:"DATABASE_PASSWORD"`

	MaxIdleConns int `yaml:"max_idle_conns,omitempty" json:"max_idle_conns,omitempty" env:"DATABASE_MAX_IDLE_CONNS"` // 最大空闲连接数，-1 表示不限制
	MaxOpenConns int `yaml:"max_open_conns,omitempty" json:"max_open_conns,omitempty" env:"DATABASE_MAX_OPEN_CONNS"` // 最大连接数，-1 表示不限制

	// PrepareStmt enables GORM's prepared statement cache. Nil keeps it enabled.
	PrepareStmt *bool `yaml:"prepare_stmt,omitempty" json:"prepare_stmt,omitempty" env:"DATABASE_PREPARE_STMT"`

	// PrepareStmtMaxSize limits cached statements when enabled. Non-positive values use GORM's default.
	PrepareStmtMaxSize int `yaml:"prepare_stmt_max_size,omitempty" json:"prepare_stmt_max_size,omitempty" env:"DATABASE_PREPARE_STMT_MAX_SIZE"`

	// ConnMaxLifetime is the maximum connection lifetime.
	// Default: 1 hour (avoid long-lived connection issues)
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime,omitempty" json:"conn_max_lifetime,omitempty" env:"DATABASE_CONN_MAX_LIFETIME"`

	// ConnMaxIdleTime is the maximum idle time for connections.
	// Default: 10 minutes (release idle connections promptly)
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time,omitempty" json:"conn_max_idle_time,omitempty" env:"DATABASE_CONN_MAX_IDLE_TIME"`

	// ConnectTimeout is the MySQL/TiDB connection timeout.
	// Default: 5 seconds
	ConnectTimeout time.Duration `yaml:"connect_timeout,omitempty" json:"connect_timeout,omitempty" env:"DATABASE_CONNECT_TIMEOUT"`

	// ReadTimeout is the MySQL/TiDB read timeout.
	// Default: 30 seconds
	ReadTimeout time.Duration `yaml:"read_timeout,omitempty" json:"read_timeout,omitempty" env:"DATABASE_READ_TIMEOUT"`

	// WriteTimeout is the MySQL/TiDB write timeout.
	// Default: 30 seconds
	WriteTimeout time.Duration `yaml:"write_timeout,omitempty" json:"write_timeout,omitempty" env:"DATABASE_WRITE_TIMEOUT"`

	Extras map[string]string `yaml:"extras,omitempty" json:"extras,omitempty" env:"DATABASE_EXTRAS"`

	Logger Logger `json:"-" yaml:"-"`
}

func (c *Config) apply() {
	if c.Type == "" {
		c.Type = Sqlite
	}

	switch c.Type {
	case Sqlite, "sqlite3":
		c.Type = Sqlite

		if c.Address == "" {
			c.Address, _ = os.Executable()
		}

		if !strings.HasPrefix(c.Address, "file:") {
			c.Address = "file:" + c.Address
		}

		if c.Name == "" {
			c.Name = app.Name + ".db"
		}

	case MySQL:
		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 3306
		}

		if c.Name == "" {
			c.Name = app.Name
		}

		if c.ConnectTimeout == 0 {
			c.ConnectTimeout = time.Second * 5
		}

		if c.ReadTimeout == 0 {
			c.ReadTimeout = time.Second * 30
		}

		if c.WriteTimeout == 0 {
			c.WriteTimeout = time.Second * 30
		}

	case "postgres", "pg", "postgresql", "pgsql":
		c.Type = Postgres

		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 5432
		}

		if c.Name == "" {
			c.Name = app.Name
		}

	case "clickhouse", "ch":
		c.Type = ClickHouse

		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 9000 // Native protocol port
		}

		if c.Name == "" {
			c.Name = "default"
		}

	case "tidb":
		c.Type = TiDB

		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 4000
		}

		if c.Name == "" {
			c.Name = app.Name
		}

		if c.ConnectTimeout == 0 {
			c.ConnectTimeout = time.Second * 5
		}

		if c.ReadTimeout == 0 {
			c.ReadTimeout = time.Second * 30
		}

		if c.WriteTimeout == 0 {
			c.WriteTimeout = time.Second * 30
		}

	case "gaussdb":
		c.Type = GaussDB

		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 5432
		}

		if c.Name == "" {
			c.Name = app.Name
		}

	case "sqlserver", "mssql":
		c.Type = "sqlserver"

		if c.Address == "" {
			c.Address = "127.0.0.1"
		}

		if c.Port == 0 {
			c.Port = 1433
		}

		if c.Name == "" {
			c.Name = app.Name
		}
	}

	// Set default connection lifecycle values
	if c.ConnMaxLifetime == 0 {
		c.ConnMaxLifetime = time.Hour // Connection lifetime: 1 hour
	}
	if c.ConnMaxIdleTime == 0 {
		c.ConnMaxIdleTime = 10 * time.Minute // Idle timeout: 10 minutes
	}
}

func (c *Config) DSN() string {
	switch c.Type {
	case Sqlite:
		query := &url.Values{}

		dsn := fmt.Sprintf("%s.db", filepath.ToSlash(filepath.Join(c.Address, c.Name)))

		query.Set("_vacuum", "2")
		query.Set("_journal", "delete")
		query.Set("mode", "rwc")
		query.Set("_synchronous", "3")
		query.Set("cache", "shared")
		query.Set("_sync", "3")
		query.Set("_mutex", "full")
		query.Set("_timeout", "9999999")
		query.Set("_busy_timeout", "9999999")
		query.Set("_auto_vacuum", "1")

		// If password is set, use SQLCipher parameters (only effective with CGO)
		if c.Password != "" {
			query.Set("_key", c.Password)
			query.Set("_cipher", "sqlcipher")
			query.Set("_kdf_iter", "256000")
		}

		// Legacy auth support (glebarez/sqlite)
		if c.Username != "" && c.Password != "" {
			query.Set("_auth", "1")
			query.Set("_auth_user", c.Username)
			query.Set("_auth_pass", c.Password)
			query.Set("_auth_crypt", "sha512")
			query.Set("_auth_salt", app.Name)
		}

		for key, value := range c.Extras {
			query.Set(key, value)
		}

		return dsn + "?" + query.Encode()

	case MySQL:
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Username, c.Password, c.Address, c.Port, c.Name)

	case Postgres:
		query := &url.Values{}
		query.Set("sslmode", "disable")
		query.Set("TimeZone", "Asia/Shanghai")

		if c.ConnectTimeout > 0 {
			query.Set("connect_timeout", fmt.Sprintf("%.0f", c.ConnectTimeout.Seconds()))
		}

		for key, value := range c.Extras {
			query.Set(key, value)
		}

		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s %s",
			c.Address, c.Port, c.Username, c.Password, c.Name, query.Encode())

	case ClickHouse:
		// ClickHouse native protocol DSN
		// clickhouse://username:password@host:port/database?dial_timeout=10s&max_execution_time=60
		query := &url.Values{}

		if c.ConnectTimeout > 0 {
			query.Set("dial_timeout", fmt.Sprintf("%.0fs", c.ConnectTimeout.Seconds()))
		} else {
			query.Set("dial_timeout", "10s")
		}

		if c.ReadTimeout > 0 {
			query.Set("read_timeout", fmt.Sprintf("%.0fs", c.ReadTimeout.Seconds()))
		} else {
			query.Set("read_timeout", "30s")
		}

		if c.WriteTimeout > 0 {
			query.Set("write_timeout", fmt.Sprintf("%.0fs", c.WriteTimeout.Seconds()))
		} else {
			query.Set("write_timeout", "30s")
		}

		for key, value := range c.Extras {
			query.Set(key, value)
		}

		if c.Username != "" && c.Password != "" {
			return fmt.Sprintf("clickhouse://%s:%s@%s:%d/%s?%s",
				c.Username, c.Password, c.Address, c.Port, c.Name, query.Encode())
		}
		return fmt.Sprintf("clickhouse://%s:%d/%s?%s",
			c.Address, c.Port, c.Name, query.Encode())

	case TiDB:
		// TiDB is MySQL-compatible, use same DSN format as MySQL
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Username, c.Password, c.Address, c.Port, c.Name)

	case GaussDB:
		// GaussDB is PostgreSQL-compatible, use same DSN format as PostgreSQL
		query := &url.Values{}
		query.Set("sslmode", "disable")
		query.Set("TimeZone", "Asia/Shanghai")

		if c.ConnectTimeout > 0 {
			query.Set("connect_timeout", fmt.Sprintf("%.0f", c.ConnectTimeout.Seconds()))
		}

		for key, value := range c.Extras {
			query.Set(key, value)
		}

		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s %s",
			c.Address, c.Port, c.Username, c.Password, c.Name, query.Encode())

	default:
		return ""
	}
}
