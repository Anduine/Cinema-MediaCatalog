package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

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
	LogTimeZone int    `yaml:"log_time_zone" env:"LOG_TIME_ZONE" env-default:"UTC"`
}

type TokensConfig struct {
	SecretJWTKey string `yaml:"secret_jwt_key" env:"SECRET_JWT_KEY"`
}

type DBConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env-required:"true"`
	DBName   string `yaml:"db_name" env:"DB_NAME" env-required:"true"`
	User     string `yaml:"user" env:"DB_USER" env-required:"true"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-required:"true"`
}

type S3Config struct {
	PublicURL       string `yaml:"public_url" env:"S3_PUBLIC_URL"`
	URL             string `yaml:"url" env:"S3_URL"`
	AccessKeyID     string `yaml:"access_key_id" env:"S3_ACCESS_KEY_ID"`
	SecretAccessKey string `yaml:"secret_access_key" env:"S3_SECRET_ACCESS_KEY" env-required:"true"`
	PublicBucket    string `yaml:"public_bucket" env:"S3_PUBLIC_BUCKET"`
	PrivateBucket   string `yaml:"private_bucket" env:"S3_PRIVATE_BUCKET"`
}

type RabbitMQConfig struct {
	URL      string `yaml:"url" env:"RABBITMQ_URL"`
	User     string `yaml:"user" env:"RABBITMQ_USER"`
	Password string `yaml:"password" env:"RABBITMQ_PASSWORD" env-required:"true"`
}

func MustLoadConfig() *Config {
	_ = godotenv.Load()

	path := fetchConfigPath()
	if path == "" {
		panic("config path is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config file does not exist: " + path)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic("Failed to load config: " + err.Error())
	}

	return &cfg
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
		result = "./configs/config.yaml"
	}

	return result
}
