package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	App       App
	Postgres  Postgres
	HTTP      HTTP
	GitHubApi GitHubApi
	SMTP      SMTP
	Log       Log
}

type App struct {
	Name    string `env:"APP_NAME,required"`
	BaseURL string `env:"BASE_URL,required"`
}

type Postgres struct {
	PoolMax int32  `env:"PG_POOL_MAX,required"`
	URL     string `env:"PG_URL,required"`
}

type HTTP struct {
	Port string `env:"HTTP_PORT,required"`
}

type GitHubApi struct {
	Token string `env:"GITHUB_TOKEN"`
}

type SMTP struct {
	Host     string `env:"SMTP_HOST,required"`
	Port     int    `env:"SMTP_PORT,required"`
	Username string `env:"SMTP_USERNAME,required"`
	Password string `env:"SMTP_PASSWORD,required"`
	From     string `env:"SMTP_FROM,required"`
}

type Log struct {
	Level string `env:"LOG_LEVEL,required"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config parse error: %w", err)
	}

	return cfg, nil
}
