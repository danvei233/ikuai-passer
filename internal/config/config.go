package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"ikuaipasser/internal/support"
)

const (
	defaultConfigFile = "config.yaml"
	defaultDBPath     = "data/ikuaipasser.db"
)

type Config struct {
	AdminUsername          string `yaml:"admin_username"`
	AdminPasswordHash      string `yaml:"admin_password_hash"`
	JWTSecret              string `yaml:"jwt_secret"`
	DBDriver               string `yaml:"db_driver"`
	DBPath                 string `yaml:"db_path"`
	ServerPort             int    `yaml:"server_port"`
	PortRangeStart         int    `yaml:"port_range_start"`
	PortRangeEnd           int    `yaml:"port_range_end"`
	PortSearchRadius       int    `yaml:"port_search_radius"`
	XiaoheiAdminBaseURL    string `yaml:"xiaohei_admin_base_url"`
	XiaoheiAdminAPIKey     string `yaml:"xiaohei_admin_api_key"`
	XiaoheiAdminTimeoutSec int    `yaml:"xiaohei_admin_timeout_sec"`
}

type Manager struct {
	path string
	mu   sync.RWMutex
	cfg  Config
}

func DefaultPath() string {
	if value := os.Getenv("IKUAIPASSER_CONFIG"); value != "" {
		return value
	}

	return defaultConfigFile
}

func LoadOrInit(path string) (*Manager, error) {
	if path == "" {
		return nil, errors.New("config path is required")
	}

	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		cfg, err := defaultConfig()
		if err != nil {
			return nil, err
		}

		manager := &Manager{path: path, cfg: cfg}
		if err := manager.Save(); err != nil {
			return nil, err
		}

		return manager, nil
	}

	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, err
	}

	return &Manager{path: path, cfg: normalize(cfg)}, nil
}

func defaultConfig() (Config, error) {
	passwordHash, err := support.HashPassword("admin")
	if err != nil {
		return Config{}, err
	}

	secret, err := randomSecret(32)
	if err != nil {
		return Config{}, err
	}

	return Config{
		AdminUsername:     "admin",
		AdminPasswordHash: passwordHash,
		JWTSecret:         secret,
		DBDriver:          "sqlite",
		DBPath:            defaultDBPath,
		ServerPort:        18080,
		PortRangeStart:    20000,
		PortRangeEnd:      60000,
		PortSearchRadius:  1000,
	}, nil
}

func normalize(cfg Config) Config {
	if cfg.AdminUsername == "" {
		cfg.AdminUsername = "admin"
	}
	if cfg.DBDriver == "" {
		cfg.DBDriver = "sqlite"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = defaultDBPath
	}
	if cfg.ServerPort == 0 {
		cfg.ServerPort = 18080
	}
	if cfg.PortRangeStart == 0 {
		cfg.PortRangeStart = 20000
	}
	if cfg.PortRangeEnd == 0 {
		cfg.PortRangeEnd = 60000
	}
	if cfg.PortSearchRadius == 0 {
		cfg.PortSearchRadius = 1000
	}
	if cfg.XiaoheiAdminTimeoutSec == 0 {
		cfg.XiaoheiAdminTimeoutSec = 15
	}
	return cfg
}

func (m *Manager) Get() Config {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

func (m *Manager) Save() error {
	m.mu.RLock()
	cfg := m.cfg
	m.mu.RUnlock()

	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil && filepath.Dir(m.path) != "." {
		return err
	}

	content, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(m.path, content, 0o600)
}

func (m *Manager) UpdateAdmin(username, passwordHash string) error {
	m.mu.Lock()
	m.cfg.AdminUsername = username
	m.cfg.AdminPasswordHash = passwordHash
	m.mu.Unlock()
	return m.Save()
}

func (m *Manager) UpdateXiaoheiAdmin(baseURL, apiKey string, timeoutSec int) error {
	m.mu.Lock()
	m.cfg.XiaoheiAdminBaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	m.cfg.XiaoheiAdminAPIKey = strings.TrimSpace(apiKey)
	if timeoutSec <= 0 {
		timeoutSec = 15
	}
	m.cfg.XiaoheiAdminTimeoutSec = timeoutSec
	m.mu.Unlock()
	return m.Save()
}

func randomSecret(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
