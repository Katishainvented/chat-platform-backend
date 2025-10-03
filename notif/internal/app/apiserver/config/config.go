package config

import "github.com/BurntSushi/toml"

type Config struct {
	BindAddr     string   `toml:"bind_addr"`
	LogLevel     string   `toml:"log_level"`
	DatabaseURL  string   `toml:"database_url"`
	RedisAddr    string   `toml:"redis_addr"`
	KafkaBrokers []string `toml:"kafka_brokers"`
}

func NewConfig(configPath string) (*Config, error) {
	config := &Config{}
	if _, err := toml.DecodeFile(configPath, config); err != nil {
		return nil, err
	}
	return config, nil
}
