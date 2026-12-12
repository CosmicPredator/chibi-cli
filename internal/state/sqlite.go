package state

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// schema declares the SQLite tables and indexes used by local state.
const schema = `
CREATE TABLE IF NOT EXISTS metadata (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS secrets (
	name TEXT PRIMARY KEY,
	value BLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS state_entries (
	collection TEXT NOT NULL,
	media_type TEXT NOT NULL,
	position INTEGER NOT NULL,
	id INTEGER NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	format TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT '',
	progress INTEGER NOT NULL DEFAULT 0,
	total INTEGER NOT NULL DEFAULT 0,
	next_episode INTEGER NOT NULL DEFAULT 0,
	airing_at INTEGER NOT NULL DEFAULT 0,
	score REAL NOT NULL DEFAULT 0,
	notes TEXT NOT NULL DEFAULT '',
	deleted INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (collection, media_type, id)
);
CREATE INDEX IF NOT EXISTS idx_state_title ON state_entries(collection, media_type, title COLLATE NOCASE);
CREATE INDEX IF NOT EXISTS idx_state_status_order ON state_entries(collection, media_type, status, position);
`

// Load reads a SQLite snapshot, importing a neighboring legacy JSON file if needed.
func Load(path string) (Store, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return migrateLegacyJSON(path)
	} else if err != nil {
		return Store{}, err
	}
	db, err := openDatabase(path)
	if err != nil {
		return Store{}, fmt.Errorf("open local state database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return Store{}, err
	}
	return readStore(db)
}

// Save atomically replaces the database contents with the supplied snapshot.
func Save(path string, store Store) error {
	db, err := openDatabase(path)
	if err != nil {
		return fmt.Errorf("open local state database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM state_entries`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM metadata`); err != nil {
		return err
	}
	metadata := []struct{ key, value string }{
		{"user", store.User},
		{"pulled_at", store.PulledAt.Format(time.RFC3339Nano)},
	}
	for _, item := range metadata {
		if _, err := tx.Exec(`INSERT INTO metadata(key, value) VALUES(?, ?)`, item.key, item.value); err != nil {
			return err
		}
	}
	for position, entry := range store.Anime {
		if err := insertEntry(tx, "anime", position, entry, "ANIME"); err != nil {
			return err
		}
	}
	for position, entry := range store.Manga {
		if err := insertEntry(tx, "manga", position, entry, "MANGA"); err != nil {
			return err
		}
	}
	for position, entry := range store.Pending {
		if err := insertEntry(tx, "pending", position, entry, entry.Type); err != nil {
			return err
		}
	}
	for position, entry := range store.PendingOriginals {
		if err := insertEntry(tx, "original", position, entry, entry.Type); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListEntries reads a media type from SQLite, using the status index when filtered.
func ListEntries(path, mediaType, status string) ([]Entry, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if _, err := Load(path); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	db, err := openDatabase(path)
	if err != nil {
		return nil, fmt.Errorf("open local state database: %w", err)
	}
	defer db.Close()
	if err := initialize(db); err != nil {
		return nil, err
	}
	collection := strings.ToLower(mediaType)
	query := `SELECT media_type, id, title, format, status, progress, total, next_episode, airing_at, score, notes, deleted
		FROM state_entries WHERE collection = ? AND media_type = ?`
	args := []any{collection, strings.ToUpper(mediaType)}
	if strings.ToUpper(status) != "ALL" {
		query += ` AND status = ?`
		args = append(args, strings.ToUpper(status))
	}
	query += ` ORDER BY position`
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		var entry Entry
		var deleted int
		if err := rows.Scan(&entry.Type, &entry.ID, &entry.Title, &entry.Format, &entry.Status,
			&entry.Progress, &entry.Total, &entry.NextEpisode, &entry.AiringAt, &entry.Score, &entry.Notes, &deleted); err != nil {
			return nil, err
		}
		entry.Deleted = deleted != 0
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// openDatabase opens a private SQLite file and configures its connection.
func openDatabase(path string) (*sql.DB, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			return nil, err
		}
		if err := file.Close(); err != nil {
			return nil, err
		}
		if err := os.Chmod(path, 0600); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if path != ":memory:" {
		if _, err := db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
			db.Close()
			return nil, err
		}
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// initialize creates the current schema and indexes when they are missing.
func initialize(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("initialize local state database: %w", err)
	}
	return nil
}

// insertEntry writes one ordered entry into its local or staged collection.
func insertEntry(tx *sql.Tx, collection string, position int, entry Entry, mediaType string) error {
	if mediaType == "" {
		switch collection {
		case "anime":
			mediaType = "ANIME"
		case "manga":
			mediaType = "MANGA"
		}
	}
	deleted := 0
	if entry.Deleted {
		deleted = 1
	}
	_, err := tx.Exec(`INSERT INTO state_entries
		(collection, media_type, position, id, title, format, status, progress, total, next_episode, airing_at, score, notes, deleted)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		collection, mediaType, position, entry.ID, entry.Title, entry.Format, entry.Status,
		entry.Progress, entry.Total, entry.NextEpisode, entry.AiringAt, entry.Score, entry.Notes, deleted)
	return err
}

// readStore reconstructs the complete application snapshot from SQLite rows.
func readStore(db *sql.DB) (Store, error) {
	var store Store
	rows, err := db.Query(`SELECT key, value FROM metadata`)
	if err != nil {
		return store, err
	}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			rows.Close()
			return store, err
		}
		switch key {
		case "user":
			store.User = value
		case "pulled_at":
			if value != "" {
				store.PulledAt, err = time.Parse(time.RFC3339Nano, value)
				if err != nil {
					rows.Close()
					return store, fmt.Errorf("read pull timestamp: %w", err)
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return store, err
	}
	rows.Close()
	for _, collection := range []string{"anime", "manga", "pending", "original"} {
		entries, err := readEntries(db, collection)
		if err != nil {
			return store, err
		}
		switch collection {
		case "anime":
			store.Anime = entries
		case "manga":
			store.Manga = entries
		case "pending":
			store.Pending = entries
		case "original":
			store.PendingOriginals = entries
		}
	}
	return store, nil
}

// readEntries returns one named collection in its saved order.
func readEntries(db *sql.DB, collection string) ([]Entry, error) {
	rows, err := db.Query(`SELECT media_type, id, title, format, status, progress, total, next_episode, airing_at, score, notes, deleted
		FROM state_entries WHERE collection = ? ORDER BY position`, collection)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		var entry Entry
		var deleted int
		if err := rows.Scan(&entry.Type, &entry.ID, &entry.Title, &entry.Format, &entry.Status,
			&entry.Progress, &entry.Total, &entry.NextEpisode, &entry.AiringAt, &entry.Score, &entry.Notes, &deleted); err != nil {
			return nil, err
		}
		entry.Deleted = deleted != 0
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// migrateLegacyJSON imports state.json once and leaves it in place as a backup.
func migrateLegacyJSON(path string) (Store, error) {
	var empty Store
	legacyPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".json"
	data, err := os.ReadFile(legacyPath)
	if errors.Is(err, os.ErrNotExist) {
		return empty, fmt.Errorf("no local state; run chibi pull first: %w", os.ErrNotExist)
	}
	if err != nil {
		return empty, err
	}
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return empty, fmt.Errorf("migrate legacy local state: %w", err)
	}
	if err := Save(path, store); err != nil {
		return empty, fmt.Errorf("save migrated SQLite state: %w", err)
	}
	return store, nil
}
