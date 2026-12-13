// Package config loads Chibi's OAuth defaults, theme preferences, and encryption key.
package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// DefaultClientID and DefaultClientSecret are populated by generated release
// credentials when present; source builds keep them empty by default.
var (
	DefaultClientID     = ""
	DefaultClientSecret = ""
	TokenEncryptionKey  = "" // Embedded AES key; source builds generate a private local key.
)

// RedirectURL must match the redirect URI registered with AniList.
const RedirectURL = "https://anilist.co/api/v2/oauth/pin"

// EncryptionKey returns the embedded key or creates a private local key for source builds.
func EncryptionKey(configDir string) ([]byte, error) {
	if TokenEncryptionKey != "" {
		if len(TokenEncryptionKey) == 64 {
			key, err := hex.DecodeString(TokenEncryptionKey)
			if err == nil {
				return key, nil
			}
		}
		key := []byte(TokenEncryptionKey)
		if len(key) != 32 {
			return nil, fmt.Errorf("token encryption key must be 32 bytes or 64 hexadecimal characters (got %d bytes)", len(key))
		}
		return key, nil
	}
	return localEncryptionKey(filepath.Join(configDir, "token.key"))
}

// localEncryptionKey loads or securely creates the source-build AES key file.
func localEncryptionKey(path string) ([]byte, error) {
	key, err := os.ReadFile(path)
	if err == nil {
		if len(key) != 32 {
			return nil, fmt.Errorf("local token encryption key at %s must contain exactly 32 bytes", path)
		}
		if err := os.Chmod(path, 0600); err != nil {
			return nil, fmt.Errorf("secure local token encryption key: %w", err)
		}
		return key, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read local token encryption key: %w", err)
	}
	key = make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("generate local token encryption key: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return localEncryptionKey(path)
	}
	if err != nil {
		return nil, fmt.Errorf("create local token encryption key: %w", err)
	}
	if _, err = file.Write(key); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("write local token encryption key: %w", err)
	}
	return key, nil
}

// Theme contains the semantic terminal colors used by Chibi's output.
type Theme struct {
	Primary        string `toml:"primary" json:"primary"`                 // Primary accent and command labels.
	Success        string `toml:"success" json:"success"`                 // Successful operations and additions.
	Warning        string `toml:"warning" json:"warning"`                 // Warnings and progress metrics.
	Error          string `toml:"error" json:"error"`                     // Errors and removed values.
	TableHeader    string `toml:"table_header" json:"table_header"`       // Table headings.
	TableID        string `toml:"table_id" json:"table_id"`               // Media identifiers.
	TableFormat    string `toml:"table_format" json:"table_format"`       // Anime countdowns and manga formats.
	TableMetric    string `toml:"table_metric" json:"table_metric"`       // Progress and score values.
	TableRepeating string `toml:"table_repeating" json:"table_repeating"` // Rewatch/re-read marker.
	KeyText        string `toml:"key_text" json:"key_text"`               // Detail-view field names.
	ValueText      string `toml:"value_text" json:"value_text"`           // Detail-view values.
	Spinner        string `toml:"spinner" json:"spinner"`                 // Loading indicators.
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

// Config holds the legacy plaintext token and configured theme.
type Config struct {
	AccessToken string `toml:"access_token,omitempty"` // Legacy plaintext token, migrated to SQLite.
	Theme       Theme  `toml:"theme"`                  // Inline theme overrides.
}

// Paths names the files stored in Chibi's user configuration directory.
type Paths struct {
	Dir        string // Private per-user Chibi directory.
	ConfigFile string // OAuth configuration path.
	StateFile  string // SQLite database path.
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
	return Paths{Dir: dir, ConfigFile: filepath.Join(dir, "config.toml"), StateFile: filepath.Join(dir, "state.db")}, nil
}

// Load reads a TOML config file and fills missing theme values with defaults.
func Load(path string) (Config, error) {
	cfg := Config{Theme: DefaultTheme()}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config file %s: %w", path, err)
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config file %s: %w", path, err)
	}
	return cfg, nil
}

// Save writes configuration as TOML with private file permissions.
func Save(path string, cfg Config) error {
	// Secrets belong in the encrypted SQLite secrets table, never in TOML.
	cfg.AccessToken = ""
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}
	return AtomicWrite(path, data, 0600)
}

// HasPlaintextSecrets reports whether a TOML file still contains non-empty credentials.
func HasPlaintextSecrets(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var values map[string]any
	if toml.Unmarshal(data, &values) != nil {
		return false
	}
	for _, name := range []string{"client_id", "client_secret", "access_token"} {
		if value, ok := values[name].(string); ok && strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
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
