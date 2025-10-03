package config

import (
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	BindAddr      string     `toml:"bind_addr"`
	LogLevel      string     `toml:"log_level"`
	DatabaseURL   string     `toml:"database_url"`
	AuthAddr      string     `toml:"auth_addr"`
	RedisAddr     string     `toml:"redis_addr"`
	RedisPassword string     `toml:"redis_password"`
	KafkaBrokers  []string   `toml:"kafka_brokers"`
	GRPC          GRPCConfig `toml:"grpc"`
}

type GRPCConfig struct {
	Port    int           `toml:"port"`
	Timeout time.Duration `toml:"timeout"`
}

func NewConfig(configPath string) (*Config, error) {
	config := &Config{
		BindAddr:     ":8686",
		LogLevel:     "debug",
		AuthAddr:     "localhost:44044",
		KafkaBrokers: []string{"localhost:9092"},
		GRPC: GRPCConfig{
			Timeout: 5 * time.Second,
		},
	}

	_, err := toml.DecodeFile(configPath, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
