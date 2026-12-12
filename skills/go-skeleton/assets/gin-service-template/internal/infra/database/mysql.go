package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"example.com/gin-layout/internal/diagnostic"
	"example.com/gin-layout/internal/infra"
)

const (
	mysqlDefaultPort       = 3306                   // 默认端口
	defaultMaxOpenConns    = 20                     // 默认连接池最大连接数
	defaultMaxIdleConns    = 5                      // 默认连接池最大空闲连接数
	defaultConnMaxLifetime = 3 * time.Minute        // 默认连接最大复用时长
	defaultPingTimeout     = 3 * time.Second        // 默认启动 Ping 超时
	slowQueryThreshold     = 200 * time.Millisecond // GORM 慢查询阈值
)

type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	Params   map[string]string
	Pool     MySQLPool
}

type MySQLPool struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	PingTimeout     time.Duration
}

// validate 校验数据库连接必填项。
func (c MySQLConfig) validate() error {
	if c.Host == "" {
		return fmt.Errorf("infra.mysql.host is required")
	}
	if c.User == "" {
		return fmt.Errorf("infra.mysql.user is required")
	}
	if c.Database == "" {
		return fmt.Errorf("infra.mysql.database is required")
	}
	if c.Port < 0 || c.Port > 65535 {
		return fmt.Errorf("invalid infra.mysql.port")
	}
	if c.Pool.MaxOpenConns < 0 || c.Pool.MaxIdleConns < 0 || c.Pool.ConnMaxLifetime < 0 || c.Pool.PingTimeout < 0 {
		return fmt.Errorf("infra.mysql.pool settings must not be negative")
	}

	return nil
}

// applyDefaults 为未设置的连接参数补全默认值。
func (c *MySQLConfig) applyDefaults() {
	if c.Port == 0 {
		c.Port = mysqlDefaultPort
	}
	c.Pool.applyDefaults()
}

// applyDefaults 为未设置的连接池参数补全默认值。
func (p *MySQLPool) applyDefaults() {
	if p.MaxOpenConns <= 0 {
		p.MaxOpenConns = defaultMaxOpenConns
	}
	if p.MaxIdleConns <= 0 {
		p.MaxIdleConns = defaultMaxIdleConns
	}
	if p.ConnMaxLifetime <= 0 {
		p.ConnMaxLifetime = defaultConnMaxLifetime
	}
	if p.PingTimeout <= 0 {
		p.PingTimeout = defaultPingTimeout
	}
}

type mysqlResource struct {
	db *gorm.DB
}

var _ infra.Resource[*gorm.DB] = (*mysqlResource)(nil)

// mysqlLogger 避免 GORM Scan 的进程级记录器将 SQL 参数写入实例日志。
type mysqlLogger struct {
	gormlogger.Interface
	log   *slog.Logger
	level gormlogger.LogLevel
}

// LogMode implements [gormlogger.Interface.LogMode].
func (l mysqlLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	l.Interface = l.Interface.LogMode(level)
	l.level = level
	return l
}

// Trace implements [gormlogger.Interface.Trace].
func (l mysqlLogger) Trace(ctx context.Context, begin time.Time, trace func() (string, int64), err error) {
	if err != nil && !errors.Is(err, gormlogger.ErrRecordNotFound) {
		// 失败由协议入口告警。排查时可开启 Debug 查看耗时和错误码。
		if l.level >= gormlogger.Error && l.log.Enabled(ctx, slog.LevelDebug) {
			_, rows := trace()
			l.log.DebugContext(ctx, "database query failed",
				"duration", time.Since(begin), "rows", rows, "error", diagnostic.Summary(err))
		}
		return
	}
	l.Interface.Trace(ctx, begin, func() (string, int64) {
		_, rows := trace()
		return "[SQL omitted]", rows
	}, err)
}

// ParamsFilter 保留普通查询的 SQL 占位符。
func (l mysqlLogger) ParamsFilter(_ context.Context, query string, _ ...any) (string, []any) {
	return query, nil
}

// NewQueryLogger 创建隐藏 SQL 和参数的 GORM 日志器，正常的未找到记录不触发错误告警。
func NewQueryLogger(logger *slog.Logger) gormlogger.Interface {
	gormLogger := gormlogger.NewSlogLogger(logger, gormlogger.Config{
		SlowThreshold:             slowQueryThreshold,
		LogLevel:                  gormlogger.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
	})
	return mysqlLogger{Interface: gormLogger, log: logger, level: gormlogger.Warn}
}

// NewMySQL 校验连接参数、补全默认值并返回已通过 Ping 的 GORM 资源。
// logger 用于记录数据库诊断日志，调用方负责关闭返回的资源。
func NewMySQL(ctx context.Context, cfg MySQLConfig, logger *slog.Logger) (infra.Resource[*gorm.DB], error) {
	// 校验配置。
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	// 补全默认值。
	cfg.applyDefaults()

	// 构造驱动配置，并将诊断日志接入应用日志器。
	driverCfg := mysqldriver.Config{
		User:                 cfg.User,
		Passwd:               cfg.Password,
		Net:                  "tcp",
		Addr:                 net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		DBName:               cfg.Database,
		Params:               cfg.Params,
		ParseTime:            true,
		Loc:                  time.Local,
		AllowNativePasswords: true,
	}

	// 解析 params 中的驱动连接选项。
	parsedConfig, err := mysqldriver.ParseDSN(driverCfg.FormatDSN())
	if err != nil {
		return nil, diagnostic.Wrap("parse mysql connection options", err)
	}
	dbLogger := logger.With("component", "mysql")
	parsedConfig.Logger = slog.NewLogLogger(dbLogger.Handler(), slog.LevelWarn)
	connector, err := mysqldriver.NewConnector(parsedConfig)
	if err != nil {
		return nil, diagnostic.Wrap("create mysql connector", err)
	}
	sqlDB := sql.OpenDB(connector)

	// 使用已有连接池创建 GORM，并配置慢查询与参数化日志。
	// 示例使用 MySQL 8.4，跳过驱动的无超时版本探测，由 PingContext 建立连接。
	db, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      sqlDB,
		DSNConfig:                 parsedConfig,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DisableAutomaticPing: true, Logger: NewQueryLogger(dbLogger)})
	if err != nil {
		_ = sqlDB.Close()
		return nil, diagnostic.Wrap("open mysql", err)
	}

	// 设置连接池限制。
	sqlDB.SetMaxOpenConns(cfg.Pool.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.Pool.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.Pool.ConnMaxLifetime)

	// 在启动时探测数据库，失败时关闭连接池。
	resource := &mysqlResource{db: db}
	pingCtx, cancel := context.WithTimeout(ctx, cfg.Pool.PingTimeout)
	defer cancel()
	if err := resource.Ping(pingCtx); err != nil {
		_ = resource.Close()
		return nil, diagnostic.Wrap("ping mysql", err)
	}
	return resource, nil
}

// Client implements [infra.Resource.Client].
func (r *mysqlResource) Client() *gorm.DB {
	return r.db
}

// Close implements [infra.Resource.Close].
func (r *mysqlResource) Close() error {
	pool, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	return pool.Close()
}

// Ping implements [infra.Resource.Ping].
func (r *mysqlResource) Ping(ctx context.Context) error {
	pool, err := r.db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	return pool.PingContext(ctx)
}
