package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ListenAddr         string `yaml:"listen_addr"`
	DataDir            string `yaml:"data_dir"`
	ConfigDir          string `yaml:"config_dir"`
	DatabasePath       string `yaml:"database_path"`
	MediaRoot          string `yaml:"media_root"`
	CredentialKeyFile  string `yaml:"credential_key_file"`
	SessionSecret      string `yaml:"session_secret"`
	SetupToken         string `yaml:"setup_token"`
	UpdateRepo         string `yaml:"update_repo"`
	SecureCookies      bool   `yaml:"secure_cookies"`
	AllowSetupTokenLog bool   `yaml:"allow_setup_token_log"`
}

func Defaults() Config {
	return Config{
		ListenAddr:         "127.0.0.1:8080",
		UpdateRepo:         "",
		AllowSetupTokenLog: true,
	}
}

func DefaultDirs(goos string, getenv func(string) string) (string, string) {
	if goos == "windows" {
		base := getenv("LOCALAPPDATA")
		if base == "" {
			base = "."
		}
		return filepath.Join(base, "Hanabi", "data"), filepath.Join(base, "Hanabi", "config")
	}
	home := getenv("HOME")
	if home == "" {
		home = "."
	}
	dataBase := getenv("XDG_DATA_HOME")
	if dataBase == "" {
		dataBase = filepath.Join(home, ".local", "share")
	}
	configBase := getenv("XDG_CONFIG_HOME")
	if configBase == "" {
		configBase = filepath.Join(home, ".config")
	}
	return filepath.Join(dataBase, "hanabi"), filepath.Join(configBase, "hanabi")
}

func Load(args []string, getenv func(string) string, goos string) (Config, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	if goos == "" {
		goos = runtime.GOOS
	}
	cfg := Defaults()
	cfg.DataDir, cfg.ConfigDir = DefaultDirs(goos, getenv)

	fs := flag.NewFlagSet("hanabi", flag.ContinueOnError)
	var configFile string
	fs.StringVar(&cfg.ListenAddr, "listen", getenv("HANABI_LISTEN_ADDR"), "HTTP listen address")
	fs.StringVar(&cfg.DataDir, "data-dir", getenv("HANABI_DATA_DIR"), "Data directory")
	fs.StringVar(&cfg.ConfigDir, "config-dir", getenv("HANABI_CONFIG_DIR"), "Config directory")
	fs.StringVar(&configFile, "config", "", "Path to config YAML")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if cfg.DataDir == "" || cfg.ConfigDir == "" {
		data, conf := DefaultDirs(goos, getenv)
		if cfg.DataDir == "" {
			cfg.DataDir = data
		}
		if cfg.ConfigDir == "" {
			cfg.ConfigDir = conf
		}
	}
	if configFile == "" {
		configFile = filepath.Join(cfg.ConfigDir, "config.yaml")
	}
	if err := loadYAML(configFile, &cfg); err != nil {
		return Config{}, err
	}
	applyEnv(&cfg, getenv)
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = defaultListen()
	}
	cfg.DataDir = cleanPath(cfg.DataDir)
	cfg.ConfigDir = cleanPath(cfg.ConfigDir)
	if cfg.DatabasePath == "" {
		cfg.DatabasePath = filepath.Join(cfg.DataDir, "hanabi.db")
	}
	if cfg.MediaRoot == "" {
		cfg.MediaRoot = filepath.Join(cfg.DataDir, "media")
	}
	if cfg.CredentialKeyFile == "" {
		cfg.CredentialKeyFile = filepath.Join(cfg.ConfigDir, "credential.key")
	}
	if cfg.DatabasePath == "" || cfg.MediaRoot == "" || cfg.CredentialKeyFile == "" {
		return Config{}, errors.New("database, media, and credential key paths are required")
	}
	return cfg, nil
}

func loadYAML(path string, cfg *Config) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	return nil
}

func applyEnv(cfg *Config, getenv func(string) string) {
	envs := map[string]*string{
		"HANABI_LISTEN_ADDR":    &cfg.ListenAddr,
		"HANABI_DATA_DIR":       &cfg.DataDir,
		"HANABI_CONFIG_DIR":     &cfg.ConfigDir,
		"HANABI_DATABASE_PATH":  &cfg.DatabasePath,
		"HANABI_MEDIA_ROOT":     &cfg.MediaRoot,
		"HANABI_CREDENTIAL_KEY": &cfg.CredentialKeyFile,
		"HANABI_SESSION_SECRET": &cfg.SessionSecret,
		"HANABI_SETUP_TOKEN":    &cfg.SetupToken,
		"HANABI_UPDATE_REPO":    &cfg.UpdateRepo,
	}
	for key, target := range envs {
		if value := getenv(key); value != "" {
			*target = value
		}
	}
	if value := strings.ToLower(getenv("HANABI_SECURE_COOKIES")); value == "true" || value == "1" {
		cfg.SecureCookies = true
	}
}

func defaultListen() string {
	return "127.0.0.1:8080"
}

func cleanPath(path string) string {
	if path == "" {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return filepath.Clean(path)
}
