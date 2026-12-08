// Package state stores downloaded lists and pending edits in SQLite.
package state

import (
	"time"
)

// Store is the complete local snapshot, including unapplied changes.
type Store struct {
	User             string    `json:"user"`                        // AniList username last pulled.
	PulledAt         time.Time `json:"pulled_at"`                   // Time of the most recent successful pull.
	Anime            []Entry   `json:"anime"`                       // Cached anime entries.
	Manga            []Entry   `json:"manga"`                       // Cached manga entries.
	Pending          []Entry   `json:"pending,omitempty"`           // Staged values waiting to be pushed.
	PendingOriginals []Entry   `json:"pending_originals,omitempty"` // Values restored by prune.
}

// Entry is one anime or manga list record cached from AniList or staged locally.
type Entry struct {
	ID          int     `json:"id"`                     // AniList media ID.
	Title       string  `json:"title"`                  // Display title cached from AniList.
	Type        string  `json:"type"`                   // ANIME or MANGA.
	Format      string  `json:"format,omitempty"`       // AniList media format.
	Status      string  `json:"status"`                 // AniList media-list status.
	Progress    int     `json:"progress"`               // Watched episodes or read chapters.
	Total       int     `json:"total"`                  // Known episode or chapter total.
	NextEpisode int     `json:"next_episode,omitempty"` // Next airing episode number.
	AiringAt    int64   `json:"airing_at,omitempty"`    // Next episode airing time as Unix seconds.
	Score       float64 `json:"score"`                  // AniList score from 0 to 100.
	Notes       string  `json:"notes,omitempty"`        // User's AniList list notes.
	Deleted     bool    `json:"deleted,omitempty"`      // Marker for entries absent before staging.
}

// Entries returns the selected local media list for "anime" or "manga".
func Entries(store *Store, mediaType string) []Entry {
	if mediaType == "anime" {
		return store.Anime
	}
	return store.Manga
}

// SetEntries replaces the selected local anime or manga list.
func SetEntries(store *Store, mediaType string, entries []Entry) {
	if mediaType == "anime" {
		store.Anime = entries
	} else {
		store.Manga = entries
	}
}

// Stage adds or replaces a pending entry while preserving its first original.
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

// PrunePending discards staged changes and restores originals when available.
// It returns the discarded count and the number that could not be restored.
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
