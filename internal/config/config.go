package config

import (
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string        `yaml:"env" env-default:"local"`
	TokenTTl time.Duration `yaml:"token_ttl" env-required:"true"`
	Grpc     GRPcConfig    `yaml:"grpc"`
	DB       DBConfig      `yaml:"db"`
}

type GRPcConfig struct {
	Port    int           `yaml:"port" env-required:"true"`
	Timeout time.Duration `yaml:"timeout" env-default:"10h"`
}

type DBConfig struct {
	Host    string `yaml:"host" env-required:"true"`
	Port    int    `yaml:"port" env-required:"true"`
	Name    string `yaml:"name" env-required:"true"`
	User    string `yaml:"user" env-required:"true"`
	Secret  string `yaml:"secret" env-required:"true"`
	SslMode string `yaml:"ssl" env-default:"disable"`
}

func MustLoad() *Config {
	path := fetchConfigPath()

	if path == "" {
		panic("config path is empty")
	}

	if _, err := os.Stat(path); os.IsNotExist(err) {
		panic("config does not exist")
	}

	var cfg Config

	err := cleanenv.ReadConfig(path, &cfg)
	if err != nil {
		panic("failed to read config")
	}
	return &cfg
}

func fetchConfigPath() string {
	var path string

	flag.StringVar(&path, "config", "", "path to config")
	flag.Parse()

	if path == "" {
		return os.Getenv("CONFIG_PATH")
	}

	return path
}
