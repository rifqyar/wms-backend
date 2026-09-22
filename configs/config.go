// Package configs provides centralized application configuration management.
// It uses Viper for multi-source config loading (YAML + env vars) with strong typing.
package configs

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config is the root configuration structure.
type Config struct {
	App           AppConfig           `mapstructure:"app"`
	Server        ServerConfig        `mapstructure:"server"`
	CORS          CORSConfig          `mapstructure:"cors"`
	Databases     DatabasesConfig     `mapstructure:"databases"`
	Redis         RedisConfig         `mapstructure:"redis"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	CSRF          CSRFConfig          `mapstructure:"csrf"`
	RateLimit     RateLimitConfig     `mapstructure:"rate_limit"`
	Observability ObservabilityConfig `mapstructure:"observability"`
	Logging       LoggingConfig       `mapstructure:"logging"`
	LogViewer     LogViewerConfig     `mapstructure:"log_viewer"`
}

// AppConfig holds general application metadata.
type AppConfig struct {
	Env string `mapstructure:"env"`
}

// ServerConfig holds HTTP server tuning parameters.
type ServerConfig struct {
	Port         int           `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
	MaxBodySize  int64         `mapstructure:"max_body_size"`
}

// CORSConfig defines cross-origin resource sharing policy.
type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
}

// DatabasesConfig holds connection configs for all logical databases.
type DatabasesConfig struct {
	Core     DatabaseConfig `mapstructure:"core"`
	Platform DatabaseConfig `mapstructure:"platform"`
	IAM      DatabaseConfig `mapstructure:"iam"`
	AuditLog DatabaseConfig `mapstructure:"auditlog"`
}

// DatabaseConfig is a single PostgreSQL connection configuration.
type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	Name            string        `mapstructure:"name"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	SSLMode         string        `mapstructure:"sslmode"`
	UsePgBouncer    bool          `mapstructure:"use_pgbouncer"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`
}

// DSN returns a PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// RedisConfig holds Redis connection parameters.
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
	PoolSize int    `mapstructure:"pool_size"`
}

// Addr returns the Redis address string.
func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig holds JWT signing secrets and expiry durations.
type JWTConfig struct {
	AccessSecret  string        `mapstructure:"access_secret"`
	RefreshSecret string        `mapstructure:"refresh_secret"`
	AccessExpiry  time.Duration `mapstructure:"access_expiry"`
	RefreshExpiry time.Duration `mapstructure:"refresh_expiry"`
}

// CSRFConfig holds CSRF token settings.
type CSRFConfig struct {
	Secret      string        `mapstructure:"secret"`
	TokenExpiry time.Duration `mapstructure:"token_expiry"`
}

// RateLimitConfig holds token bucket parameters.
type RateLimitConfig struct {
	RPS   float64 `mapstructure:"rps"`
	Burst int     `mapstructure:"burst"`
}

// ObservabilityConfig holds tracing and metrics configuration.
type ObservabilityConfig struct {
	ServiceName    string `mapstructure:"service_name"`
	OTELEndpoint   string `mapstructure:"otel_endpoint"`
	MetricsEnabled bool   `mapstructure:"metrics_enabled"`
}

// LoggingConfig holds structured logging settings.
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	EnableFile bool   `mapstructure:"enable_file"`
	FilePath   string `mapstructure:"file_path"`
}

// LogViewerConfig holds settings for the internal log viewer endpoint.
type LogViewerConfig struct {
	Token string `mapstructure:"token"`
}

// Load reads configuration from the YAML file and environment variables.
// Environment variables override YAML values. Format: DB_CORE_HOST → databases.core.host
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Ambil env state dari environment variable.
	// Sesuaikan nama env kalau di project kamu pakai nama lain.
	envState := strings.ToLower(strings.TrimSpace(
		firstNonEmpty(
			os.Getenv("APP_ENV"),
			os.Getenv("STATE"),
			os.Getenv("ENV"),
		),
	))

	configName := "config"
	if envState == "production" {
		configName = "config-production"
	}

	v.SetConfigName(configName)
	v.SetConfigType("yaml")
	v.AddConfigPath(configPath)
	v.AddConfigPath(".")

	// Allow env vars to override: e.g. SERVER_PORT overrides server.port
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	bindEnvAliases(v)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file %s.yaml: %w", configName, err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
}

func bindEnvAliases(v *viper.Viper) {
	_ = v.BindEnv("app.env", "APP_ENV", "STATE", "ENV")
	_ = v.BindEnv("server.port", "SERVER_PORT")
	_ = v.BindEnv("server.read_timeout", "SERVER_READ_TIMEOUT")
	_ = v.BindEnv("server.write_timeout", "SERVER_WRITE_TIMEOUT")
	_ = v.BindEnv("server.idle_timeout", "SERVER_IDLE_TIMEOUT")
	_ = v.BindEnv("server.max_body_size", "SERVER_MAX_BODY_SIZE")
	_ = v.BindEnv("cors.allowed_origins", "CORS_ALLOWED_ORIGINS")
	_ = v.BindEnv("cors.allow_credentials", "CORS_ALLOW_CREDENTIALS")

	bindDatabaseEnv(v, "core", "DB_CORE")
	bindDatabaseEnv(v, "platform", "DB_PLATFORM")
	bindDatabaseEnv(v, "iam", "DB_IAM")
	bindDatabaseEnv(v, "auditlog", "DB_AUDITLOG")

	_ = v.BindEnv("redis.host", "REDIS_HOST")
	_ = v.BindEnv("redis.port", "REDIS_PORT")
	_ = v.BindEnv("redis.password", "REDIS_PASSWORD")
	_ = v.BindEnv("redis.db", "REDIS_DB")
	_ = v.BindEnv("redis.pool_size", "REDIS_POOL_SIZE")
	_ = v.BindEnv("jwt.access_secret", "JWT_ACCESS_SECRET")
	_ = v.BindEnv("jwt.refresh_secret", "JWT_REFRESH_SECRET")
	_ = v.BindEnv("jwt.access_expiry", "JWT_ACCESS_EXPIRY")
	_ = v.BindEnv("jwt.refresh_expiry", "JWT_REFRESH_EXPIRY")
	_ = v.BindEnv("csrf.secret", "CSRF_SECRET")
	_ = v.BindEnv("csrf.token_expiry", "CSRF_TOKEN_EXPIRY")
	_ = v.BindEnv("rate_limit.rps", "RATE_LIMIT_RPS")
	_ = v.BindEnv("rate_limit.burst", "RATE_LIMIT_BURST")
	_ = v.BindEnv("observability.service_name", "OTEL_SERVICE_NAME", "OBSERVABILITY_SERVICE_NAME")
	_ = v.BindEnv("observability.otel_endpoint", "OTEL_EXPORTER_ENDPOINT", "OBSERVABILITY_OTEL_ENDPOINT")
	_ = v.BindEnv("observability.metrics_enabled", "METRICS_ENABLED", "OBSERVABILITY_METRICS_ENABLED")
	_ = v.BindEnv("logging.level", "LOG_LEVEL")
	_ = v.BindEnv("logging.format", "LOG_FORMAT")
	_ = v.BindEnv("logging.enable_file", "LOG_ENABLE_FILE")
	_ = v.BindEnv("logging.file_path", "LOG_FILE_PATH")
	_ = v.BindEnv("log_viewer.token", "LOG_VIEWER_TOKEN")
}

func bindDatabaseEnv(v *viper.Viper, key, envPrefix string) {
	prefix := "databases." + key + "."
	_ = v.BindEnv(prefix+"host", envPrefix+"_HOST")
	_ = v.BindEnv(prefix+"port", envPrefix+"_PORT")
	_ = v.BindEnv(prefix+"name", envPrefix+"_NAME")
	_ = v.BindEnv(prefix+"user", envPrefix+"_USER")
	_ = v.BindEnv(prefix+"password", envPrefix+"_PASSWORD")
	_ = v.BindEnv(prefix+"sslmode", envPrefix+"_SSLMODE")
	_ = v.BindEnv(prefix+"use_pgbouncer", envPrefix+"_USE_PGBOUNCER")
	_ = v.BindEnv(prefix+"max_open_conns", envPrefix+"_MAX_OPEN_CONNS")
	_ = v.BindEnv(prefix+"max_idle_conns", envPrefix+"_MAX_IDLE_CONNS")
	_ = v.BindEnv(prefix+"conn_max_lifetime", envPrefix+"_CONN_MAX_LIFETIME")
	_ = v.BindEnv(prefix+"conn_max_idle_time", envPrefix+"_CONN_MAX_IDLE_TIME")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// IsDevelopment returns true when running in a development environment.
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsProduction returns true when running in a production environment.
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}
