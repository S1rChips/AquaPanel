package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	Listen       string `json:"listen"`
	DataDir      string `json:"data_dir"`
	DatabaseDSN  string `json:"database_dsn"`
	LogFile      string `json:"log_file"`
	LogLevel     string `json:"log_level"`
	JWTSecret    string `json:"jwt_secret"`
	SessionKey   string `json:"session_key"`
	WebDir       string `json:"web_dir"`
	XrayBinary   string `json:"xray_binary"`
	XrayConfig   string `json:"xray_config"`
	XrayAssets   string `json:"xray_assets"`
	SubDomain    string `json:"sub_domain"`
	SubPath      string `json:"sub_path"`
	PanelDomain  string `json:"panel_domain"`
	PanelURL     string `json:"panel_url"`
	TLSEnabled   bool   `json:"tls_enabled"`
	TLSCert      string `json:"tls_cert"`
	TLSKey       string `json:"tls_key"`

	dataLoaded bool
}

func defaultConfig(dataDir string) *Config {
	return &Config{
		Listen:     ":5432",
		DataDir:    dataDir,
		DatabaseDSN: "",
		LogFile:    filepath.Join(dataDir, "logs", "aquapanel.log"),
		LogLevel:   "info",
		JWTSecret:  "",
		SessionKey: "",
		WebDir:     "",
		XrayBinary: "/usr/local/bin/xray",
		XrayConfig: filepath.Join(dataDir, "xray", "config.json"),
		XrayAssets: filepath.Join(dataDir, "xray", "assets"),
		SubDomain:  "",
		SubPath:    "/s",
		PanelDomain: "",
		PanelURL:   "",
	}
}

func Load(path, dataDir string) (*Config, error) {
	cfg := defaultConfig(dataDir)
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parse config %s: %w", path, err)
		}
		cfg.dataLoaded = true
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	// ensure data dir
	for _, sub := range []string{"", "logs", "xray", "xray/assets", "backups", "db"} {
		if err := os.MkdirAll(filepath.Join(cfg.DataDir, sub), 0o755); err != nil {
			return nil, err
		}
	}
	if cfg.JWTSecret == "" {
		cfg.JWTSecret = mustRandomHex(32)
	}
	if cfg.SessionKey == "" {
		cfg.SessionKey = mustRandomHex(32)
	}
	return cfg, nil
}

func (c *Config) DatabasePath() string {
	if c.DatabaseDSN != "" {
		return c.DatabaseDSN
	}
	return filepath.Join(c.DataDir, "db", "aquapanel.db")
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func mustRandomHex(n int) string {
	b := make([]byte, n)
	f, err := os.Open("/dev/urandom")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if _, err := f.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", b)
}
