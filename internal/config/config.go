// Package config loads Chibi's private OAuth settings and configurable themes.
package config

import (
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Register an AniList OAuth application and set its redirect URL to RedirectURL.
// Fill these values after creating the app in AniList developer settings.
const (
	// DefaultClientID is empty until the user registers an AniList app.
	DefaultClientID = ""
	// DefaultClientSecret is empty until the user registers an AniList app.
	DefaultClientSecret = ""
	// RedirectURL must match the redirect URI registered with AniList.
	RedirectURL = "https://anilist.co/api/v2/oauth/pin"
)

// Theme contains the semantic terminal colors used by Chibi's output.
type Theme struct {
	Primary        string `toml:"primary"`         // Primary accent and command labels.
	Success        string `toml:"success"`         // Successful operations and additions.
	Warning        string `toml:"warning"`         // Warnings and progress metrics.
	Error          string `toml:"error"`           // Errors and removed values.
	TableHeader    string `toml:"table_header"`    // Table headings.
	TableID        string `toml:"table_id"`        // Media identifiers.
	TableFormat    string `toml:"table_format"`    // Anime countdowns and manga formats.
	TableMetric    string `toml:"table_metric"`    // Progress and score values.
	TableRepeating string `toml:"table_repeating"` // Rewatch/re-read marker.
	KeyText        string `toml:"key_text"`        // Detail-view field names.
	ValueText      string `toml:"value_text"`      // Detail-view values.
	Spinner        string `toml:"spinner"`         // Loading indicators.
}

// DefaultTheme returns the built-in colors used when a theme key is unset.
func DefaultTheme() Theme {
	return Theme{
		Primary: "#7C5CFC", Success: "#20C997", Warning: "#F0AD4E", Error: "#FF6B6B",
		TableHeader: "#B48EAD", TableID: "#88C0D0", TableFormat: "#A3BE8C",
		TableMetric: "#EBCB8B", TableRepeating: "#5E81AC", KeyText: "#B48EAD",
		ValueText: "#8FBCBB", Spinner: "#81A1C1",
	}
}

// Config holds OAuth credentials, the saved token, and configured colors.
type Config struct {
	ClientID     string `toml:"client_id"`     // OAuth application client ID.
	ClientSecret string `toml:"client_secret"` // OAuth application client secret.
	AccessToken  string `toml:"access_token"`  // Saved AniList bearer token.
	Theme        Theme  `toml:"theme"`         // Inline theme overrides.
}

// Paths names the files stored in Chibi's user configuration directory.
type Paths struct {
	Dir        string // Private per-user Chibi directory.
	ConfigFile string // OAuth configuration path.
	StateFile  string // SQLite database path.
	ThemeFile  string // Per-user theme path.
}

// UserPaths creates and returns the platform-specific Chibi config paths.
func UserPaths() (Paths, error) {
	home, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	dir := filepath.Join(home, "chibi")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Paths{}, err
	}
	return Paths{Dir: dir, ConfigFile: filepath.Join(dir, "config.toml"), StateFile: filepath.Join(dir, "state.db"), ThemeFile: filepath.Join(dir, "theme.toml")}, nil
}

// Load reads a TOML config file, falling back to empty credentials and defaults.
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

// LoadTheme overlays the working-directory theme, or the user's theme if absent.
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

// mergeTheme copies only the non-empty color keys from src into dst.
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

// Save writes configuration as TOML with private file permissions.
func Save(path string, cfg Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data, 0600)
}

// SaveTheme writes theme colors as TOML with private file permissions.
func SaveTheme(path string, theme Theme) error {
	data, err := toml.Marshal(theme)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data, 0600)
}

// AtomicWrite replaces path through a same-directory temporary file.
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
