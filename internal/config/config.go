package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

const DefaultPath = "configs/config.yaml"

type Config struct {
	HTTPAddr        string
	ShutdownTimeout time.Duration
}

func Load(path string) (Config, error) {
	raw := fileConfig{
		Server: serverConfig{
			Host:            "0.0.0.0",
			Port:            8080,
			ShutdownTimeout: "10s",
		},
	}

	if path == "" {
		path = DefaultPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config file %q: %w", path, err)
	}

	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("parse config file %q: %w", path, err)
	}

	if raw.Server.Port <= 0 || raw.Server.Port > 65535 {
		return Config{}, errors.New("server.port must be between 1 and 65535")
	}

	shutdownTimeout, err := time.ParseDuration(raw.Server.ShutdownTimeout)
	if err != nil {
		return Config{}, fmt.Errorf("invalid server.shutdown_timeout %q: %w", raw.Server.ShutdownTimeout, err)
	}

	cfg := Config{
		HTTPAddr:        net.JoinHostPort(raw.Server.Host, strconv.Itoa(raw.Server.Port)),
		ShutdownTimeout: shutdownTimeout,
	}
	applyEnvOverrides(&cfg)
	return cfg, nil
}

type fileConfig struct {
	Server serverConfig `yaml:"server"`
}

type serverConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	ShutdownTimeout string `yaml:"shutdown_timeout"`
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("SERVER_HOST"); v != "" {
		_, port, splitErr := net.SplitHostPort(cfg.HTTPAddr)
		if splitErr == nil {
			cfg.HTTPAddr = net.JoinHostPort(v, port)
		}
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 && p <= 65535 {
			host, _, splitErr := net.SplitHostPort(cfg.HTTPAddr)
			if splitErr == nil {
				cfg.HTTPAddr = net.JoinHostPort(host, strconv.Itoa(p))
			}
		}
	}
	if v := os.Getenv("SHUTDOWN_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.ShutdownTimeout = d
		}
	}
}
