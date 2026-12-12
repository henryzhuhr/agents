package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultPath = "configs/config.yaml"

// Config 与 configs/config.yaml 的字段一一对应，是启动时加载的只读数据。
// 整体放入 svc.ServiceContext.Config 供 Service 读取；模块配置增多或需要安全隔离时，
// 再按业务拆分子结构（如 OrderConfig），不要新增汇总的 BusinessConfig。
type Config struct {
	HTTP     HTTPConfig  `yaml:"http"`
	GRPC     GRPCConfig  `yaml:"grpc"`
	User     UserConfig  `yaml:"user"`
	Infra    InfraConfig `yaml:"infra"`
	LogLevel LogLevel    `yaml:"log_level"`
}

type HTTPConfig struct {
	Addr string `yaml:"addr"`
}

type GRPCConfig struct {
	Addr string `yaml:"addr"`
}

// UserConfig 定义用户业务的运行选项。
type UserConfig struct {
	CacheEnabled bool `yaml:"cache_enabled"`
}

// InfraConfig 汇集外部基础设施配置；MySQL 之外的能力按需增加子段。
type InfraConfig struct {
	MySQL    MySQLConfig     `yaml:"mysql"`
	Redis    *RedisConfig    `yaml:"redis"`
	Kafka    *KafkaConfig    `yaml:"kafka"`
	RabbitMQ *RabbitMQConfig `yaml:"rabbitmq"`
}

type RedisConfig struct {
	Mode             string   `yaml:"mode"`
	URL              string   `yaml:"url"`
	Addrs            []string `yaml:"addrs"`
	MasterName       string   `yaml:"master_name"`
	Username         string   `yaml:"username"`
	Password         string   `yaml:"password"`
	SentinelUsername string   `yaml:"sentinel_username"`
	SentinelPassword string   `yaml:"sentinel_password"`
	DB               int      `yaml:"db"`
	PingTimeout      Duration `yaml:"ping_timeout"`
}

type KafkaConfig struct {
	Brokers     []string `yaml:"brokers"`
	PingTimeout Duration `yaml:"ping_timeout"`
}

type RabbitMQConfig struct {
	URL            string   `yaml:"url"`
	URLs           []string `yaml:"urls"`
	ConnectTimeout Duration `yaml:"connect_timeout"`
}

// MySQLConfig 保存连接参数和连接池配置；DSN 由 infra/database 统一构造。
type MySQLConfig struct {
	Host     string            `yaml:"host"`
	Port     int               `yaml:"port"`
	User     string            `yaml:"user"`
	Password string            `yaml:"password"`
	Database string            `yaml:"database"`
	Params   map[string]string `yaml:"params"`
	Pool     MySQLPool         `yaml:"pool"`
}

type MySQLPool struct {
	MaxOpenConns    int      `yaml:"max_open_conns"`
	MaxIdleConns    int      `yaml:"max_idle_conns"`
	ConnMaxLifetime Duration `yaml:"conn_max_lifetime"`
	PingTimeout     Duration `yaml:"ping_timeout"`
}

// LogLevel 支持 YAML 中的 debug、info、warn、error。
type LogLevel slog.Level

func (l *LogLevel) UnmarshalYAML(node *yaml.Node) error {
	var raw string
	if err := node.Decode(&raw); err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug":
		*l = LogLevel(slog.LevelDebug)
	case "", "info":
		*l = LogLevel(slog.LevelInfo)
	case "warn":
		*l = LogLevel(slog.LevelWarn)
	case "error":
		*l = LogLevel(slog.LevelError)
	default:
		return fmt.Errorf("log_level must be debug, info, warn or error")
	}
	return nil
}

// Duration 支持 YAML 中的 Go duration 写法，例如 3m、3s。
type Duration time.Duration

func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	var raw string
	if err := node.Decode(&raw); err != nil {
		return err
	}
	if strings.TrimSpace(raw) == "" {
		*d = 0
		return nil
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if parsed < 0 {
		return fmt.Errorf("duration must not be negative at line %d", node.Line)
	}
	*d = Duration(parsed)
	return nil
}

func Load() (Config, error) {
	path := os.Getenv("CONFIG_FILE")
	if path == "" {
		path = defaultPath
	}
	// CONFIG_FILE 是部署方选择的配置文件路径。
	raw, err := os.ReadFile(path) // #nosec G304 G703
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config %s: %w", path, err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, fmt.Errorf("decode trailing config %s: %w", path, err)
		}
		return Config{}, fmt.Errorf("config %s: expected a single YAML document", path)
	}
	if cfg.HTTP.Addr == "" {
		cfg.HTTP.Addr = "127.0.0.1:8080"
	}
	if err := validateListenAddr(cfg.HTTP.Addr); err != nil {
		return Config{}, fmt.Errorf("config %s: http.addr: %w", path, err)
	}
	if cfg.GRPC.Addr != "" {
		if err := validateListenAddr(cfg.GRPC.Addr); err != nil {
			return Config{}, fmt.Errorf("config %s: grpc.addr: %w", path, err)
		}
	}
	return cfg, nil
}

func validateListenAddr(addr string) error {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	return nil
}
