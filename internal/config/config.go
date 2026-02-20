package config

import "os"

type Config struct {
	PostgresURL   string
	RedisAddr     string
	RedisPassword string
	RabbitURL     string
}

func Load() *Config {
	return &Config{
		PostgresURL:   os.Getenv("POSTGRES_URL"),
		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RabbitURL:     os.Getenv("RABBIT_URL"),
	}
}
