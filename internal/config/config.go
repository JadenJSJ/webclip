package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JadenJSJ/webclip/internal/buildinfo"
)

type Config struct {
	Addr             string        `json:"addr"`
	BasePath         string        `json:"basePath"`
	DataDir          string        `json:"dataDir"`
	MaxTextBytes     int64         `json:"maxTextBytes"`
	MaxFileBytes     int64         `json:"maxFileBytes"`
	DefaultPageLimit int           `json:"defaultPageLimit"`
	MaxPageLimit     int           `json:"maxPageLimit"`
	DefaultTTL       time.Duration `json:"-"`
	ThumbMaxSize     int           `json:"thumbMaxSize"`
	AutoUpdate       bool          `json:"autoUpdate"`
	UpdateInterval   time.Duration `json:"-"`
	UpdateRepository string        `json:"updateRepository"`
}

type rawConfig struct {
	Addr             string `json:"addr"`
	BasePath         string `json:"basePath"`
	DataDir          string `json:"dataDir"`
	MaxTextBytes     int64  `json:"maxTextBytes"`
	MaxFileBytes     int64  `json:"maxFileBytes"`
	DefaultPageLimit int    `json:"defaultPageLimit"`
	MaxPageLimit     int    `json:"maxPageLimit"`
	DefaultTTL       string `json:"defaultTTL"`
	ThumbMaxSize     int    `json:"thumbMaxSize"`
	AutoUpdate       *bool  `json:"autoUpdate"`
	UpdateInterval   string `json:"updateInterval"`
	UpdateRepository string `json:"updateRepository"`
}

func Load(path string) (Config, error) {
	cfg := Config{
		Addr:             ":8080",
		BasePath:         "/",
		DataDir:          "./data",
		MaxTextBytes:     1 << 20,
		MaxFileBytes:     128 << 20,
		DefaultPageLimit: 40,
		MaxPageLimit:     100,
		DefaultTTL:       0,
		ThumbMaxSize:     480,
		AutoUpdate:       false,
		UpdateInterval:   24 * time.Hour,
		UpdateRepository: buildinfo.Repository,
	}

	if path == "" {
		path = os.Getenv("WEBCLIP_CONFIG")
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return cfg, err
		}
		var raw rawConfig
		if err := json.Unmarshal(data, &raw); err != nil {
			return cfg, err
		}
		if err := applyRaw(&cfg, raw); err != nil {
			return cfg, err
		}
	}

	if err := applyEnv(&cfg); err != nil {
		return cfg, err
	}
	cfg.BasePath = NormalizeBasePath(cfg.BasePath)
	if cfg.DataDir == "" {
		return cfg, errors.New("dataDir cannot be empty")
	}
	abs, err := filepath.Abs(cfg.DataDir)
	if err != nil {
		return cfg, err
	}
	cfg.DataDir = abs
	if cfg.DefaultPageLimit <= 0 {
		cfg.DefaultPageLimit = 40
	}
	if cfg.MaxPageLimit < cfg.DefaultPageLimit {
		cfg.MaxPageLimit = cfg.DefaultPageLimit
	}
	if cfg.ThumbMaxSize <= 0 {
		cfg.ThumbMaxSize = 480
	}
	if cfg.UpdateInterval < 15*time.Minute {
		return cfg, errors.New("updateInterval must be at least 15m")
	}
	if err := validateRepository(cfg.UpdateRepository); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func applyRaw(cfg *Config, raw rawConfig) error {
	if raw.Addr != "" {
		cfg.Addr = raw.Addr
	}
	if raw.BasePath != "" {
		cfg.BasePath = raw.BasePath
	}
	if raw.DataDir != "" {
		cfg.DataDir = raw.DataDir
	}
	if raw.MaxTextBytes > 0 {
		cfg.MaxTextBytes = raw.MaxTextBytes
	}
	if raw.MaxFileBytes > 0 {
		cfg.MaxFileBytes = raw.MaxFileBytes
	}
	if raw.DefaultPageLimit > 0 {
		cfg.DefaultPageLimit = raw.DefaultPageLimit
	}
	if raw.MaxPageLimit > 0 {
		cfg.MaxPageLimit = raw.MaxPageLimit
	}
	if raw.ThumbMaxSize > 0 {
		cfg.ThumbMaxSize = raw.ThumbMaxSize
	}
	if raw.DefaultTTL != "" {
		d, err := time.ParseDuration(raw.DefaultTTL)
		if err != nil || d < 0 {
			return errors.New("defaultTTL must be a non-negative duration")
		}
		cfg.DefaultTTL = d
	}
	if raw.AutoUpdate != nil {
		cfg.AutoUpdate = *raw.AutoUpdate
	}
	if raw.UpdateInterval != "" {
		d, err := time.ParseDuration(raw.UpdateInterval)
		if err != nil {
			return errors.New("updateInterval must be a valid duration")
		}
		cfg.UpdateInterval = d
	}
	if raw.UpdateRepository != "" {
		cfg.UpdateRepository = raw.UpdateRepository
	}
	return nil
}

func applyEnv(cfg *Config) error {
	if v := os.Getenv("WEBCLIP_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("WEBCLIP_BASE_PATH"); v != "" {
		cfg.BasePath = v
	}
	if v := os.Getenv("WEBCLIP_DATA_DIR"); v != "" {
		cfg.DataDir = v
	}
	if v := os.Getenv("WEBCLIP_MAX_TEXT_BYTES"); v != "" {
		value, err := parsePositiveInt64("WEBCLIP_MAX_TEXT_BYTES", v)
		if err != nil {
			return err
		}
		cfg.MaxTextBytes = value
	}
	if v := os.Getenv("WEBCLIP_MAX_FILE_BYTES"); v != "" {
		value, err := parsePositiveInt64("WEBCLIP_MAX_FILE_BYTES", v)
		if err != nil {
			return err
		}
		cfg.MaxFileBytes = value
	}
	if v := os.Getenv("WEBCLIP_DEFAULT_PAGE_LIMIT"); v != "" {
		value, err := parsePositiveInt("WEBCLIP_DEFAULT_PAGE_LIMIT", v)
		if err != nil {
			return err
		}
		cfg.DefaultPageLimit = value
	}
	if v := os.Getenv("WEBCLIP_MAX_PAGE_LIMIT"); v != "" {
		value, err := parsePositiveInt("WEBCLIP_MAX_PAGE_LIMIT", v)
		if err != nil {
			return err
		}
		cfg.MaxPageLimit = value
	}
	if v := os.Getenv("WEBCLIP_DEFAULT_TTL"); v != "" {
		value, err := time.ParseDuration(v)
		if err != nil || value < 0 {
			return errors.New("WEBCLIP_DEFAULT_TTL must be a non-negative duration")
		}
		cfg.DefaultTTL = value
	}
	if v := os.Getenv("WEBCLIP_THUMB_MAX_SIZE"); v != "" {
		value, err := parsePositiveInt("WEBCLIP_THUMB_MAX_SIZE", v)
		if err != nil {
			return err
		}
		cfg.ThumbMaxSize = value
	}
	if v := os.Getenv("WEBCLIP_AUTO_UPDATE"); v != "" {
		value, err := strconv.ParseBool(v)
		if err != nil {
			return errors.New("WEBCLIP_AUTO_UPDATE must be true or false")
		}
		cfg.AutoUpdate = value
	}
	if v := os.Getenv("WEBCLIP_UPDATE_INTERVAL"); v != "" {
		value, err := time.ParseDuration(v)
		if err != nil {
			return errors.New("WEBCLIP_UPDATE_INTERVAL must be a valid duration")
		}
		cfg.UpdateInterval = value
	}
	if v := os.Getenv("WEBCLIP_UPDATE_REPOSITORY"); v != "" {
		cfg.UpdateRepository = v
	}
	return nil
}

func parsePositiveInt64(name, value string) (int64, error) {
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func parsePositiveInt(name, value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return parsed, nil
}

func validateRepository(repository string) error {
	parts := strings.Split(repository, "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return errors.New("updateRepository must use owner/repository format")
	}
	return nil
}

func NormalizeBasePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return path
}

func JoinBase(basePath, suffix string) string {
	basePath = NormalizeBasePath(basePath)
	suffix = strings.TrimPrefix(suffix, "/")
	if basePath == "/" {
		return "/" + suffix
	}
	return basePath + suffix
}
