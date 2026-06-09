package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	Cache    CacheConfig    `yaml:"cache"`
	Log      LogConfig      `yaml:"log"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret"`
	ExpireHour int    `yaml:"expire_hour"`
	Issuer     string `yaml:"issuer"`
}

type CacheConfig struct {
	Type     string `yaml:"type"`
	Capacity int    `yaml:"capacity"`
	TTL      int    `yaml:"ttl"`
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

var globalConfig *Config

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	globalConfig = cfg
	return cfg, nil
}

func Get() *Config {
	if globalConfig == nil {
		globalConfig = &Config{
			Server: ServerConfig{Port: 8081, Mode: "release"},
			Database: DatabaseConfig{
				Driver: "sqlite",
				DSN:    "data/ecommerce.db",
			},
			JWT: JWTConfig{
				Secret:     "ecommerce-platform-secret-2024",
				ExpireHour: 24,
				Issuer:     "ecommerce-platform",
			},
			Cache: CacheConfig{
				Type:     "memory",
				Capacity: 10000,
				TTL:      300,
			},
			Log: LogConfig{
				Level:  "info",
				Format: "json",
			},
		}
	}
	return globalConfig
}
