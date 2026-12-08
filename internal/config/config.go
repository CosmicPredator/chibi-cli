package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Register an AniList OAuth application and set its redirect URL to RedirectURL.
// Fill these values after creating the app in AniList developer settings.
const (
	DefaultClientID     = ""
	DefaultClientSecret = ""
	RedirectURL         = "https://anilist.co/api/v2/oauth/pin"
)

type Theme struct {
	Primary        string `toml:"primary"`
	Success        string `toml:"success"`
	Warning        string `toml:"warning"`
	Error          string `toml:"error"`
	TableHeader    string `toml:"table_header"`
	TableID        string `toml:"table_id"`
	TableFormat    string `toml:"table_format"`
	TableMetric    string `toml:"table_metric"`
	TableRepeating string `toml:"table_repeating"`
	KeyText        string `toml:"key_text"`
	ValueText      string `toml:"value_text"`
	Spinner        string `toml:"spinner"`
}

func DefaultTheme() Theme {
	return Theme{
		Primary: "#7C5CFC", Success: "#20C997", Warning: "#F0AD4E", Error: "#FF6B6B",
		TableHeader: "#B48EAD", TableID: "#88C0D0", TableFormat: "#A3BE8C",
		TableMetric: "#EBCB8B", TableRepeating: "#5E81AC", KeyText: "#B48EAD",
		ValueText: "#8FBCBB", Spinner: "#81A1C1",
	}
}

type Config struct {
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	AccessToken  string `toml:"access_token"`
	Theme        Theme  `toml:"theme"`
}

type Paths struct {
	Dir        string
	ConfigFile string
	StateFile  string
	ThemeFile  string
}

func UserPaths() (Paths, error) {
	home, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	dir := filepath.Join(home, "chibi")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Paths{}, err
	}
	return Paths{Dir: dir, ConfigFile: filepath.Join(dir, "config.toml"), StateFile: filepath.Join(dir, "state.json"), ThemeFile: filepath.Join(dir, "theme.toml")}, nil
}

func Load(path string) Config {
	cfg := Config{
		ClientID: DefaultClientID, ClientSecret: DefaultClientSecret,
		Theme: DefaultTheme(),
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = toml.Unmarshal(data, &cfg)
	}
	if cfg.ClientID == "" {
		cfg.ClientID = DefaultClientID
	}
	if cfg.ClientSecret == "" {
		cfg.ClientSecret = DefaultClientSecret
	}
	return cfg
}

func LoadTheme(cfg *Config, userTheme string) {
	path := userTheme
	if _, err := os.Stat("theme.toml"); err == nil {
		path = "theme.toml"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var theme Theme
	if toml.Unmarshal(data, &theme) != nil {
		return
	}
	mergeTheme(&cfg.Theme, theme)
}

func mergeTheme(dst *Theme, src Theme) {
	if src.Primary != "" {
		dst.Primary = src.Primary
	}
	if src.Success != "" {
		dst.Success = src.Success
	}
	if src.Warning != "" {
		dst.Warning = src.Warning
	}
	if src.Error != "" {
		dst.Error = src.Error
	}
	if src.TableHeader != "" {
		dst.TableHeader = src.TableHeader
	}
	if src.TableID != "" {
		dst.TableID = src.TableID
	}
	if src.TableFormat != "" {
		dst.TableFormat = src.TableFormat
	}
	if src.TableMetric != "" {
		dst.TableMetric = src.TableMetric
	}
	if src.TableRepeating != "" {
		dst.TableRepeating = src.TableRepeating
	}
	if src.KeyText != "" {
		dst.KeyText = src.KeyText
	}
	if src.ValueText != "" {
		dst.ValueText = src.ValueText
	}
	if src.Spinner != "" {
		dst.Spinner = src.Spinner
	}
}

func Save(path string, cfg Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data, 0600)
}

func SaveTheme(path string, theme Theme) error {
	data, err := toml.Marshal(theme)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data, 0600)
}

func AtomicWrite(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".chibi-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = tmp.Chmod(mode); err == nil {
		_, err = tmp.Write(data)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, path)
}
