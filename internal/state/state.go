package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/CosmicPredator/chibi/internal/config"
)

type Store struct {
	User             string    `json:"user"`
	PulledAt         time.Time `json:"pulled_at"`
	Anime            []Entry   `json:"anime"`
	Manga            []Entry   `json:"manga"`
	Pending          []Entry   `json:"pending,omitempty"`
	PendingOriginals []Entry   `json:"pending_originals,omitempty"`
}

type Entry struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Type        string  `json:"type"`
	Format      string  `json:"format,omitempty"`
	Status      string  `json:"status"`
	Progress    int     `json:"progress"`
	Total       int     `json:"total"`
	NextEpisode int     `json:"next_episode,omitempty"`
	AiringAt    int64   `json:"airing_at,omitempty"`
	Score       float64 `json:"score"`
	Notes       string  `json:"notes,omitempty"`
	Deleted     bool    `json:"deleted,omitempty"`
}

func Load(path string) (Store, error) {
	var store Store
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, fmt.Errorf("no local state; run chibi pull first: %w", os.ErrNotExist)
	}
	if err != nil {
		return store, err
	}
	if err := json.Unmarshal(data, &store); err != nil {
		return store, fmt.Errorf("read local state: %w", err)
	}
	return store, nil
}

func Save(path string, store Store) error {
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return config.AtomicWrite(path, data, 0600)
}

func Entries(store *Store, mediaType string) []Entry {
	if mediaType == "anime" {
		return store.Anime
	}
	return store.Manga
}

func SetEntries(store *Store, mediaType string, entries []Entry) {
	if mediaType == "anime" {
		store.Anime = entries
	} else {
		store.Manga = entries
	}
}

func Stage(store *Store, entry Entry, original *Entry) {
	for i := range store.Pending {
		if store.Pending[i].ID == entry.ID && store.Pending[i].Type == entry.Type {
			store.Pending[i] = entry
			return
		}
	}
	store.Pending = append(store.Pending, entry)
	if original == nil {
		store.PendingOriginals = append(store.PendingOriginals, Entry{ID: entry.ID, Type: entry.Type, Deleted: true})
	} else {
		store.PendingOriginals = append(store.PendingOriginals, *original)
	}
}

// PrunePending discards staged changes and restores their original local entries.
func PrunePending(store *Store) (int, int) {
	if len(store.Pending) == 0 {
		return 0, 0
	}
	count, unrestored := len(store.Pending), 0
	for i, staged := range store.Pending {
		if i >= len(store.PendingOriginals) {
			unrestored++
			continue
		}
		original := store.PendingOriginals[i]
		if staged.ID != original.ID || staged.Type != original.Type {
			unrestored++
			continue
		}
		mediaType := "manga"
		if original.Type == "ANIME" {
			mediaType = "anime"
		}
		entries := Entries(store, mediaType)
		found := -1
		for i := range entries {
			if entries[i].ID == original.ID {
				found = i
				break
			}
		}
		if original.Deleted {
			if found >= 0 {
				entries = append(entries[:found], entries[found+1:]...)
			}
		} else if found >= 0 {
			entries[found] = original
		} else {
			entries = append(entries, original)
		}
		SetEntries(store, mediaType, entries)
	}
	store.Pending = nil
	store.PendingOriginals = nil
	return count, unrestored
}
