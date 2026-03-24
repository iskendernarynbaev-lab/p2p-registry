package config

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	neturl "net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const DefaultPath = "configs/config.yaml"
const DefaultDotEnvPath = ".env"

type Config struct {
	HTTPAddr        string
	ShutdownTimeout time.Duration
	Database        DatabaseConfig
}

type DatabaseConfig struct {
	URL             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func Load(path string) (Config, error) {
	if err := loadDotEnv(DefaultDotEnvPath); err != nil {
		return Config{}, err
	}

	raw := fileConfig{
		Server: serverConfig{
			ListenAddr:      ":8080",
			ShutdownTimeout: "10s",
		},
		Database: databaseFileConfig{
			URL:             "",
			MaxOpenConns:    25,
			MaxIdleConns:    25,
			ConnMaxLifetime: "30m",
			ConnMaxIdleTime: "15m",
		},
	}

	if path == "" {
		path = DefaultPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("open config file %q: %w", path, err)
		}
	} else {
		expanded := os.ExpandEnv(string(data))
		if err := yaml.Unmarshal([]byte(expanded), &raw); err != nil {
			return Config{}, fmt.Errorf("parse config file %q: %w", path, err)
		}
	}

	cfg, err := toConfig(raw)
	if err != nil {
		return Config{}, err
	}

	applyEnvOverrides(&cfg)
	if err := validateConfig(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func loadDotEnv(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("open dotenv file %q: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)

		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if setErr := os.Setenv(key, value); setErr != nil {
			return fmt.Errorf("set env var %q from dotenv: %w", key, setErr)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read dotenv file %q: %w", path, err)
	}
	return nil
}

type fileConfig struct {
	Server   serverConfig       `yaml:"server"`
	Database databaseFileConfig `yaml:"database"`
}

type serverConfig struct {
	ListenAddr      string `yaml:"listen_addr"`
	ShutdownTimeout string `yaml:"shutdown_timeout"`
}

type databaseFileConfig struct {
	URL             string `yaml:"url"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime string `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime string `yaml:"conn_max_idle_time"`
}

func toConfig(raw fileConfig) (Config, error) {
	if raw.Server.ListenAddr == "" {
		return Config{}, errors.New("server.listen_addr is required")
	}

	shutdownTimeout, err := time.ParseDuration(raw.Server.ShutdownTimeout)
	if err != nil {
		return Config{}, fmt.Errorf("invalid server.shutdown_timeout %q: %w", raw.Server.ShutdownTimeout, err)
	}

	connMaxLifetime, err := time.ParseDuration(raw.Database.ConnMaxLifetime)
	if err != nil {
		return Config{}, fmt.Errorf("invalid database.conn_max_lifetime %q: %w", raw.Database.ConnMaxLifetime, err)
	}

	connMaxIdleTime, err := time.ParseDuration(raw.Database.ConnMaxIdleTime)
	if err != nil {
		return Config{}, fmt.Errorf("invalid database.conn_max_idle_time %q: %w", raw.Database.ConnMaxIdleTime, err)
	}

	return Config{
		HTTPAddr:        raw.Server.ListenAddr,
		ShutdownTimeout: shutdownTimeout,
		Database: DatabaseConfig{
			URL:             raw.Database.URL,
			MaxOpenConns:    raw.Database.MaxOpenConns,
			MaxIdleConns:    raw.Database.MaxIdleConns,
			ConnMaxLifetime: connMaxLifetime,
			ConnMaxIdleTime: connMaxIdleTime,
		},
	}, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("LISTEN_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("SHUTDOWN_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.ShutdownTimeout = d
		}
	}

	if v := os.Getenv("DATABASE_URL"); v != "" {
		cfg.Database.URL = v
	} else {
		cfg.Database.URL = ""
	}
	if v := os.Getenv("DB_MAX_OPEN_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Database.MaxOpenConns = n
		}
	}
	if v := os.Getenv("DB_MAX_IDLE_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Database.MaxIdleConns = n
		}
	}
	if v := os.Getenv("DB_CONN_MAX_LIFETIME"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Database.ConnMaxLifetime = d
		}
	}
	if v := os.Getenv("DB_CONN_MAX_IDLE_TIME"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.Database.ConnMaxIdleTime = d
		}
	}
}

func validateConfig(cfg Config) error {
	if cfg.HTTPAddr == "" {
		return errors.New("listen address is empty")
	}
	if _, err := net.ResolveTCPAddr("tcp", cfg.HTTPAddr); err != nil {
		return fmt.Errorf("invalid listen address %q: %w", cfg.HTTPAddr, err)
	}

	if cfg.Database.URL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if _, err := neturl.Parse(cfg.Database.URL); err != nil {
		return fmt.Errorf("invalid database.url: %w", err)
	}

	if cfg.Database.MaxOpenConns < 0 {
		return errors.New("database.max_open_conns must be >= 0")
	}
	if cfg.Database.MaxIdleConns < 0 {
		return errors.New("database.max_idle_conns must be >= 0")
	}
	if cfg.Database.ConnMaxLifetime < 0 {
		return errors.New("database.conn_max_lifetime must be >= 0")
	}
	if cfg.Database.ConnMaxIdleTime < 0 {
		return errors.New("database.conn_max_idle_time must be >= 0")
	}

	return nil
}
