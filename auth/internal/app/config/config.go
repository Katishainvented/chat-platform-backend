package config

import "time"

type Config struct {
	BindAddr    string `toml:"bind_addr"`
	LogLevel    string `toml:"log_level"`
	DatabaseURL string `toml:"database_url"`
	SessionKey  string `toml:"session_key"`

	S3 struct {
		Bucket    string `toml:"bucket"`
		Region    string `toml:"region"`
		Endpoint  string `toml:"endpoint"`
		AccessKey string `toml:"access_key"`
		SecretKey string `toml:"secret_key"`
	} `toml:"s3"`

	GRPC struct {
		Port    int           `toml:"port"`
		Timeout time.Duration `toml:"timeout"`
	} `toml:"grpc"`
}

func NewConfig() *Config {
	c := &Config{
		BindAddr:    ":8585",
		LogLevel:    "debug",
		DatabaseURL: "postgres://postgres:randomTry6@localhost:5432/messenger_auth?sslmode=disable",
		SessionKey:  "your-session-key-very-secret",
	}
	c.GRPC.Port = 44044
	c.GRPC.Timeout = 5 * time.Second

	c.S3.Bucket = "my-bucket-name"
	c.S3.Region = "us-east-1"
	c.S3.Endpoint = "http://localhost:9000"
	c.S3.AccessKey = "minioadmin"
	c.S3.SecretKey = "minioadmin"

	return c
}
