package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	App            AppConfig            `yaml:"app"`
	Database       DatabaseConfig       `yaml:"database"`
	Redis          RedisConfig          `yaml:"redis"`
	JWT            JWTConfig            `yaml:"jwt"`
	Stripe         StripeConfig         `yaml:"stripe"`
	Fraud          FraudConfig          `yaml:"fraud"`
	Reconciliation ReconciliationConfig `yaml:"reconciliation"`
	Logging        LoggingConfig        `yaml:"logging"`
}

type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Port    int    `yaml:"port"`
	Env     string `yaml:"env"`
}

type DatabaseConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	Name            string `yaml:"name"`
	SSLMode         string `yaml:"sslmode"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

type RedisConfig struct {
	URL      string `yaml:"url"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
	PoolSize int    `yaml:"pool_size"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpiryHours int    `yaml:"expiry_hours"`
}

type StripeConfig struct {
	SecretKey      string `yaml:"secret_key"`
	PublishableKey string `yaml:"publishable_key"`
	WebhookSecret  string `yaml:"webhook_secret"`
}

type FraudConfig struct {
	MaxTxnPerMinute             int `yaml:"max_txn_per_minute"`
	MaxAmountPerTxn             int `yaml:"max_amount_per_txn"`
	MaxFailures                 int `yaml:"max_failures"`
	FailureBlockDurationMinutes int `yaml:"failure_block_duration_minutes"`
}

type ReconciliationConfig struct {
	CronSchedule       string `yaml:"cron_schedule"`
	SettlementFilePath string `yaml:"settlement_file_path"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

func LoadConfig(configPath string) (*Config, error) {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		// .env file is optional
	}

	// Read YAML config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Override with environment variables
	overrideWithEnv(&config)

	return &config, nil
}

func overrideWithEnv(config *Config) {
	if val := os.Getenv("DB_HOST"); val != "" {
		config.Database.Host = val
	}
	if val := os.Getenv("DB_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			config.Database.Port = port
		}
	}
	if val := os.Getenv("DB_USER"); val != "" {
		config.Database.User = val
	}
	if val := os.Getenv("DB_PASSWORD"); val != "" {
		config.Database.Password = val
	}
	if val := os.Getenv("DB_NAME"); val != "" {
		config.Database.Name = val
	}
	if val := os.Getenv("DB_SSLMODE"); val != "" {
		config.Database.SSLMode = val
	}

	if val := os.Getenv("REDIS_URL"); val != "" {
		config.Redis.URL = val
	}
	if val := os.Getenv("REDIS_PASSWORD"); val != "" {
		config.Redis.Password = val
	}

	if val := os.Getenv("JWT_SECRET"); val != "" {
		config.JWT.Secret = val
	}
	if val := os.Getenv("JWT_EXPIRY_HOURS"); val != "" {
		if hours, err := strconv.Atoi(val); err == nil {
			config.JWT.ExpiryHours = hours
		}
	}

	if val := os.Getenv("STRIPE_SECRET_KEY"); val != "" {
		config.Stripe.SecretKey = val
	}
	if val := os.Getenv("STRIPE_PUBLISHABLE_KEY"); val != "" {
		config.Stripe.PublishableKey = val
	}
	if val := os.Getenv("STRIPE_WEBHOOK_SECRET"); val != "" {
		config.Stripe.WebhookSecret = val
	}

	if val := os.Getenv("APP_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			config.App.Port = port
		}
	}
	if val := os.Getenv("APP_ENV"); val != "" {
		config.App.Env = val
	}
	if val := os.Getenv("LOG_LEVEL"); val != "" {
		config.Logging.Level = val
	}

	if val := os.Getenv("FRAUD_MAX_TXN_PER_MINUTE"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			config.Fraud.MaxTxnPerMinute = max
		}
	}
	if val := os.Getenv("FRAUD_MAX_AMOUNT_PER_TXN"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			config.Fraud.MaxAmountPerTxn = max
		}
	}
	if val := os.Getenv("FRAUD_MAX_FAILURES"); val != "" {
		if max, err := strconv.Atoi(val); err == nil {
			config.Fraud.MaxFailures = max
		}
	}
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode)
}

func (c *DatabaseConfig) ConnMaxLifetimeDuration() time.Duration {
	return time.Duration(c.ConnMaxLifetime) * time.Second
}
