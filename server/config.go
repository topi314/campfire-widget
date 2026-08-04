package server

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/BurntSushi/toml"
)

func LoadConfig(cfgPath string) (Config, error) {
	file, err := os.Open(cfgPath)
	if err != nil {
		return Config{}, fmt.Errorf("failed to open config file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	cfg := defaultConfig()
	if _, err = toml.NewDecoder(file).Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to decode config file: %w", err)
	}

	return cfg, nil
}

func defaultConfig() Config {
	return Config{
		Log: LogConfig{
			Level:     slog.LevelInfo,
			Format:    LogFormatText,
			AddSource: false,
		},
		Server: ServerConfig{
			Addr:      ":8080",
			PublicURL: "http://localhost:8080",
		},
		API: APIConfig{
			BaseURL: "https://campfire-tools.topi.wtf",
		},
	}
}

type Config struct {
	Dev    bool         `toml:"dev"`
	Log    LogConfig    `toml:"log"`
	Server ServerConfig `toml:"server"`
	API    APIConfig    `toml:"api"`
}

func (c Config) String() string {
	return fmt.Sprintf("Dev: %t\nLog: %s\nServer: %s\nAPI: %s",
		c.Dev,
		c.Log,
		c.Server,
		c.API,
	)
}

type LogFormat string

const (
	LogFormatJSON LogFormat = "json"
	LogFormatText LogFormat = "text"
)

type LogConfig struct {
	Level     slog.Level `toml:"level"`
	Format    LogFormat  `toml:"format"`
	AddSource bool       `toml:"add_source"`
}

func (c LogConfig) String() string {
	return fmt.Sprintf("\n Level: %s\n Format: %s\n AddSource: %t",
		c.Level,
		c.Format,
		c.AddSource,
	)
}

type ServerConfig struct {
	Addr      string `toml:"addr"`
	PublicURL string `toml:"public_url"`
}

func (c ServerConfig) String() string {
	return fmt.Sprintf("\n Addr: %s\n PublicURL: %s",
		c.Addr,
		c.PublicURL,
	)
}

type APIConfig struct {
	BaseURL string `toml:"base_url"`
}

func (c APIConfig) String() string {
	return fmt.Sprintf("\n BaseURL: %s", c.BaseURL)
}
