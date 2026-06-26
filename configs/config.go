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
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// DSN returns a PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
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

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file %s.yaml: %w", configName, err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &cfg, nil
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
