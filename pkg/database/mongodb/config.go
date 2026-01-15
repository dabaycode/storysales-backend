package mongodb

import (
	"time"
)

type Config struct {
	Addrs        []string      `yaml:"addrs"          json:"addrs"          env:"MONGO_ADDRESS"`
	Auth         *AuthConfig   `yaml:"auth"           json:"auth"`
	Database     string        `yaml:"database"       json:"database"       env:"MONGO_INITDB_DATABASE"`
	AuthDatabase string        `yaml:"auth_database"  json:"auth_database"  env:"MONGO_AUTH_DATABASE"`
	Timeout      time.Duration `yaml:"timeout"        json:"timeout"        env:"MONGO_TIMEOUT"`
	WTimeout     time.Duration `yaml:"wTimeout"       json:"wTimeout"       env:"MONGO_WRITE_TIMEOUT"`
	PoolLimit    uint64        `yaml:"poolLimit"      json:"poolLimit"      env:"MONGO_POOL_LIMIT"`
}

type AuthConfig struct {
	Mechanism string `yaml:"mechanism" json:"mechanism" env:"MONGO_MECHANISM"`
	User      string `yaml:"user"      json:"user"      env:"MONGO_INITDB_ROOT_USERNAME"`
	Password  string `yaml:"password"  json:"password"  env:"MONGO_INITDB_ROOT_PASSWORD"`
}

func NewDefaultConfig() *Config {
	return &Config{
		Auth: &AuthConfig{},
	}
}
