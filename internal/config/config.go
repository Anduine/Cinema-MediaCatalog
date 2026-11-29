package config

import (
	"bytes"
	"errors"
	"flag"
	"io/fs"
	"log/slog"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

const defaultConfigPath = "./configs/config.yaml"

type Config struct {
	Port          string         `yaml:"port" env:"PORT" env-default:"8080"`
	Timeout       time.Duration  `yaml:"timeout" env:"TIMEOUT" env-default:"5s"`
	ApiGatewayURL string         `yaml:"api_gateway_url" env:"API_GATEWAY_URL"`
	Logger        LoggerConfig   `yaml:"logger"`
	Tokens        TokensConfig   `yaml:"tokens"`
	DB            DBConfig       `yaml:"db"`
	S3            S3Config       `yaml:"s3"`
	RabbitMQ      RabbitMQConfig `yaml:"rabbitmq"`
}

type LoggerConfig struct {
	Env         string `yaml:"env" env:"ENV" env-default:"local"`
	LogLevel    string `yaml:"log_level" env:"LOG_LEVEL" env-default:"info"`
	LogTimeZone int    `yaml:"log_time_zone" env:"LOG_TIME_ZONE" env-default:"0"`
}

type TokensConfig struct {
	SecretJWTKey string `yaml:"secret_jwt_key" env:"SECRET_JWT_KEY"`
}

type DBConfig struct {
	Host     string `yaml:"host" env:"DB_HOST"`
	DBName   string `yaml:"db_name" env:"DB_NAME"`
	User     string `yaml:"user" env:"DB_USER" `
	Password string `yaml:"password" env:"DB_PASSWORD"`
}

type S3Config struct {
	PublicURL       string `yaml:"public_url" env:"S3_PUBLIC_ADDRESS"`
	URL             string `yaml:"url" env:"S3_ADDRESS"`
	AccessKeyID     string `yaml:"access_key_id" env:"S3_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secret_access_key" env:"S3_SECRET_ACCESS_KEY"`
	PublicBucket    string `yaml:"public_bucket" env:"S3_PUBLIC_BUCKET"`
	PrivateBucket   string `yaml:"private_bucket" env:"S3_PRIVATE_BUCKET"`
}

type RabbitMQConfig struct {
	URL      string `yaml:"url" env:"RABBITMQ_URL"`
	User     string `yaml:"user" env:"RABBITMQ_USER"`
	Password string `yaml:"password" env:"RABBITMQ_PASSWORD"`
}

// hierarchy: environment > .env > yaml-file > env-default.
func MustLoadConfig() *Config {
	loadDotEnv()

	var cfg Config

	path := fetchConfigPath()

	envLoaded := false

	switch {
	case path == "":
		slog.Info("config path is empty, reading environment variables only")
	case !hasConfigContent(path):
		slog.Info("config file is missing or empty, reading environment variables only", "path", path)
	default:
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			slog.Error("failed to read config file, falling back to environment variables", "path", path, "err", err)
			break
		}
		envLoaded = true
	}

	if !envLoaded {
		readEnv(&cfg)
	}

	cfg.validate()

	return &cfg
}

func readEnv(cfg *Config) {
	if err := cleanenv.ReadEnv(cfg); err != nil {
		slog.Error("failed to read environment variables", "err", err)
	}
}

func loadDotEnv() {
	if err := godotenv.Load(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			slog.Info(".env file not found, using process environment")
			return
		}
		slog.Warn("failed to load .env file, using process environment", "err", err)
	}
}

func hasConfigContent(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("failed to read config file", "path", path, "err", err)
		}
		return false
	}

	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")) // UTF-8 BOM

	return len(bytes.TrimSpace(data)) > 0
}

func (c *Config) validate() {
	for _, setting := range []struct {
		env   string
		value string
	}{
		{"API_GATEWAY_URL", c.ApiGatewayURL},
		{"SECRET_JWT_KEY", c.Tokens.SecretJWTKey},
		{"DB_HOST", c.DB.Host},
		{"DB_NAME", c.DB.DBName},
		{"DB_USER", c.DB.User},
		{"DB_PASSWORD", c.DB.Password},
		{"S3_ADDRESS", c.S3.URL},
		{"S3_PUBLIC_ADDRESS", c.S3.PublicURL},
		{"S3_ACCESS_KEY_ID", c.S3.AccessKeyID},
		{"S3_SECRET_ACCESS_KEY", c.S3.SecretAccessKey},
		{"RABBITMQ_URL", c.RabbitMQ.URL},
	} {
		if setting.value == "" {
			slog.Warn("setting is empty", "env", setting.env)
		}
	}
}

func fetchConfigPath() string {
	var result string

	// --config="path/to/config.yaml"
	flag.StringVar(&result, "config", "", "path to config file")
	flag.Parse()

	if result == "" {
		result = os.Getenv("CONFIG_PATH")
	}

	if result == "" {
		result = defaultConfigPath
	}

	return result
}
