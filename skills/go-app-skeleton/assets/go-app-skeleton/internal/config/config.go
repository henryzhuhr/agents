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

// Config 保存启动时从 YAML 文件加载的只读配置。
type Config struct {
	HTTP     HTTPConfig  `yaml:"http"`
	GRPC     GRPCConfig  `yaml:"grpc"`
	Infra    InfraConfig `yaml:"infra"`
	LogLevel LogLevel    `yaml:"log_level"`
}

type HTTPConfig struct {
	Addr string `yaml:"addr"`
}

type GRPCConfig struct {
	Addr string `yaml:"addr"`
}

// InfraConfig 只启用明确配置的资源。
type InfraConfig struct {
	MySQL    *MySQLConfig    `yaml:"mysql"`
	Redis    *RedisConfig    `yaml:"redis"`
	Kafka    *KafkaConfig    `yaml:"kafka"`
	RabbitMQ *RabbitMQConfig `yaml:"rabbitmq"`
}

type RedisConfig struct {
	Mode                       string   `yaml:"mode"`
	URL                        string   `yaml:"url"`
	Addrs                      []string `yaml:"addrs"`
	MasterName                 string   `yaml:"master_name"`
	Username                   string   `yaml:"username"`
	Password                   string   `yaml:"password"`
	SentinelUsername           string   `yaml:"sentinel_username"`
	SentinelPassword           string   `yaml:"sentinel_password"`
	DB                         int      `yaml:"db"`
	PingTimeout                Duration `yaml:"ping_timeout"`
	ClusterStateReloadInterval Duration `yaml:"cluster_state_reload_interval"`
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
		return fmt.Errorf("line %d: %w", node.Line, errLogLevel)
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
	if err != nil || parsed < 0 {
		return fmt.Errorf("line %d: %w", node.Line, errDuration)
	}
	*d = Duration(parsed)
	return nil
}

var (
	errLogLevel = errors.New("log_level must be debug, info, warn or error")
	errDuration = errors.New("expected a non-negative duration")
)

// YAML 的类型错误和语法错误可能包含配置值。只保留行号和已知的错误分类。
func decodeError(err error) error {
	if errors.Is(err, errLogLevel) || errors.Is(err, errDuration) {
		return err
	}
	reason := "invalid YAML"
	detail := strings.TrimPrefix(err.Error(), "yaml: ")
	var fields *yaml.TypeError
	if errors.As(err, &fields) && len(fields.Errors) > 0 {
		reason, detail = "invalid config field or type", fields.Errors[0]
	}
	var line int
	if n, _ := fmt.Sscanf(detail, "line %d:", &line); n == 1 && line > 0 {
		return fmt.Errorf("line %d: %s", line, reason)
	}
	return errors.New(reason)
}

// Load 读取并校验入口指定的配置文件。
func Load(path string) (Config, error) {
	raw, err := os.ReadFile(path) // #nosec G304 G703
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config %s: %w", path, decodeError(err))
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, fmt.Errorf("decode trailing config %s: %w", path, decodeError(err))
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
	host, port, err := net.SplitHostPort(addr)
	if err != nil || strings.ContainsAny(host, "@/\\?# \r\n\t") {
		return errors.New("expected host:port")
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	return nil
}
