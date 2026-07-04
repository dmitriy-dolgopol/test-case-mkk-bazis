// Package config загружает конфигурацию приложения из config.yaml с возможностью
// переопределения значений переменными окружения (префикс APP_).
package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type ServerConfig struct {
	Port                   int `mapstructure:"port"`
	ReadTimeoutSeconds     int `mapstructure:"read_timeout_seconds"`
	WriteTimeoutSeconds    int `mapstructure:"write_timeout_seconds"`
	ShutdownTimeoutSeconds int `mapstructure:"shutdown_timeout_seconds"`
}

func (s ServerConfig) ReadTimeout() time.Duration {
	return time.Duration(s.ReadTimeoutSeconds) * time.Second
}

func (s ServerConfig) WriteTimeout() time.Duration {
	return time.Duration(s.WriteTimeoutSeconds) * time.Second
}

func (s ServerConfig) ShutdownTimeout() time.Duration {
	return time.Duration(s.ShutdownTimeoutSeconds) * time.Second
}

type DatabaseConfig struct {
	Host                   string `mapstructure:"host"`
	Port                   int    `mapstructure:"port"`
	User                   string `mapstructure:"user"`
	Password               string `mapstructure:"password"`
	Name                   string `mapstructure:"name"`
	MaxOpenConns           int    `mapstructure:"max_open_conns"`
	MaxIdleConns           int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetimeMinutes int    `mapstructure:"conn_max_lifetime_minutes"`
}

func (d DatabaseConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(d.ConnMaxLifetimeMinutes) * time.Minute
}

// DSN возвращает строку подключения к MySQL в формате go-sql-driver/mysql.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4&loc=UTC&multiStatements=true&clientFoundRows=true",
		d.User, d.Password, d.Host, d.Port, d.Name,
	)
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret   string `mapstructure:"secret"`
	TTLHours int    `mapstructure:"ttl_hours"`
}

func (j JWTConfig) TTL() time.Duration {
	return time.Duration(j.TTLHours) * time.Hour
}

type RateLimitConfig struct {
	RequestsPerMinute int `mapstructure:"requests_per_minute"`
}

type CacheConfig struct {
	TaskListTTLSeconds int `mapstructure:"task_list_ttl_seconds"`
}

func (c CacheConfig) TaskListTTL() time.Duration {
	return time.Duration(c.TaskListTTLSeconds) * time.Second
}

type EmailConfig struct {
	CircuitBreakerMaxFailures    int `mapstructure:"circuit_breaker_max_failures"`
	CircuitBreakerTimeoutSeconds int `mapstructure:"circuit_breaker_timeout_seconds"`
}

func (e EmailConfig) CircuitBreakerTimeout() time.Duration {
	return time.Duration(e.CircuitBreakerTimeoutSeconds) * time.Second
}

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
	Cache     CacheConfig     `mapstructure:"cache"`
	Email     EmailConfig     `mapstructure:"email"`
}

// Load читает config.yaml (или файл по пути configPath, если задан) и
// накладывает переопределения из переменных окружения с префиксом APP_.
func Load(configPath string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.AddConfigPath(".")
	}

	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	// viper.AutomaticEnv() не подхватывает вложенные ключи при Unmarshal без
	// явного связывания, поэтому регистрируем их вручную.
	bindEnvKeys(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func bindEnvKeys(v *viper.Viper) {
	keys := []string{
		"server.port", "server.read_timeout_seconds", "server.write_timeout_seconds", "server.shutdown_timeout_seconds",
		"database.host", "database.port", "database.user", "database.password", "database.name",
		"database.max_open_conns", "database.max_idle_conns", "database.conn_max_lifetime_minutes",
		"redis.addr", "redis.password", "redis.db",
		"jwt.secret", "jwt.ttl_hours",
		"rate_limit.requests_per_minute",
		"cache.task_list_ttl_seconds",
		"email.circuit_breaker_max_failures", "email.circuit_breaker_timeout_seconds",
	}
	for _, k := range keys {
		_ = v.BindEnv(k)
	}
}
