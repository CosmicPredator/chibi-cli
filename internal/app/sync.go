package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/CosmicPredator/chibi/internal/anilist"
	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
)

// pullSummary describes the local snapshot saved by one successful pull.
type pullSummary struct {
	User       string    `json:"user"`
	AnimeCount int       `json:"anime_count"`
	MangaCount int       `json:"manga_count"`
	PulledAt   time.Time `json:"pulled_at"`
}

// syncSummary describes the remote push and local refresh completed by sync.
type syncSummary struct {
	Pushed int         `json:"pushed"`
	Pulled pullSummary `json:"pulled"`
}

// pull downloads both media lists and reports the saved snapshot.
func pull(client *anilist.Client, path string, cmd PullCmd, palette output.Palette) error {
	result, err := downloadLists(client, path, cmd.User, palette)
	if err != nil {
		return err
	}
	if palette.JSON {
		return output.JSONValue(result)
	}
	fmt.Println(palette.OK.Render(fmt.Sprintf("✓ Downloaded local state for %s (%d anime, %d manga)", result.User, result.AnimeCount, result.MangaCount)))
	return nil
}

// downloadLists fetches both media lists and saves a deduplicated local snapshot.
func downloadLists(client *anilist.Client, path, selectedUser string, palette output.Palette) (pullSummary, error) {
	if client.Token == "" {
		return pullSummary{}, errors.New("authentication required: run chibi auth login")
	}
	store, err := state.Load(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return pullSummary{}, err
	}
	if len(store.Pending) > 0 {
		return pullSummary{}, errors.New("local changes are staged; run chibi push or chibi sync before pulling")
	}
	stop := output.StartSpinner("Pulling AniList lists", palette.Spinner)
	defer stop()

	user := selectedUser
	if user == "" {
		data, err := client.Query(`query { Viewer { name } }`, nil)
		if err != nil {
			return pullSummary{}, err
		}
		var viewer struct {
			Viewer struct {
				Name string `json:"name"`
			} `json:"Viewer"`
		}
		if err := json.Unmarshal(data, &viewer); err != nil {
			return pullSummary{}, err
		}
		if viewer.Viewer.Name == "" {
			return pullSummary{}, errors.New("AniList did not return a viewer name; pass --user explicitly")
		}
		user = viewer.Viewer.Name
	}
	query := `query ($type: MediaType!, $userName: String!) {
		MediaListCollection(userName: $userName, type: $type) {
			lists { entries { status progress score notes media { id type format episodes chapters title { romaji english } nextAiringEpisode { episode airingAt } } } }
		}
	}`
	variables := map[string]any{"userName": user}
	for _, mediaType := range []string{"ANIME", "MANGA"} {
		variables["type"] = mediaType
		data, err := client.Query(query, variables)
		if err != nil {
			return pullSummary{}, err
		}
		var response struct {
			MediaListCollection struct {
				Lists []struct {
					Entries []struct {
						Status   string  `json:"status"`
						Progress int     `json:"progress"`
						Score    float64 `json:"score"`
						Notes    string  `json:"notes"`
						Media    struct {
							ID                int    `json:"id"`
							Format            string `json:"format"`
							Episodes          int    `json:"episodes"`
							Chapters          int    `json:"chapters"`
							NextAiringEpisode struct {
								Episode  int   `json:"episode"`
								AiringAt int64 `json:"airingAt"`
							} `json:"nextAiringEpisode"`
							Title struct {
								Romaji  string `json:"romaji"`
								English string `json:"english"`
							} `json:"title"`
						} `json:"media"`
					} `json:"entries"`
				} `json:"lists"`
			} `json:"MediaListCollection"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return pullSummary{}, err
		}
		entries := make([]state.Entry, 0)
		seenMedia := make(map[int]struct{})
		for _, list := range response.MediaListCollection.Lists {
			for _, item := range list.Entries {
				// AniList may return the same entry in both its status and custom list groups.
				// The local snapshot stores one row per media ID and media type.
				if _, exists := seenMedia[item.Media.ID]; exists {
					continue
				}
				seenMedia[item.Media.ID] = struct{}{}
				title := item.Media.Title.English
				if title == "" {
					title = item.Media.Title.Romaji
				}
				total := item.Media.Episodes
				if mediaType == "MANGA" {
					total = item.Media.Chapters
				}
				entries = append(entries, state.Entry{ID: item.Media.ID, Title: title, Type: mediaType, Format: item.Media.Format, Status: item.Status, Progress: item.Progress, Total: total, NextEpisode: item.Media.NextAiringEpisode.Episode, AiringAt: item.Media.NextAiringEpisode.AiringAt, Score: item.Score, Notes: item.Notes})
			}
		}
		state.SetEntries(&store, strings.ToLower(mediaType), entries)
	}
	store.User = user
	store.PulledAt = time.Now()
	store.Pending = nil
	store.PendingOriginals = nil
	if err := state.Save(path, store); err != nil {
		return pullSummary{}, err
	}
	stop()
	return pullSummary{User: user, AnimeCount: len(store.Anime), MangaCount: len(store.Manga), PulledAt: store.PulledAt}, nil
}

// push sends pending entries sequentially and clears them after full success.
func push(client *anilist.Client, path string, palette output.Palette) error {
	count, err := pushPending(client, path, palette)
	if err != nil {
		return err
	}
	if palette.JSON {
		return output.JSONValue(map[string]any{"pushed": count})
	}
	if count == 0 {
		fmt.Println(palette.OK.Render("✓ No staged changes"))
		return nil
	}
	fmt.Println(palette.OK.Render("✓ Staged changes pushed"))
	return nil
}

// pushPending applies staged entries and returns how many were sent.
func pushPending(client *anilist.Client, path string, palette output.Palette) (int, error) {
	if client.Token == "" {
		return 0, errors.New("authentication required: run chibi auth login")
	}
	store, err := state.Load(path)
	if err != nil {
		return 0, err
	}
	if len(store.Pending) == 0 {
		return 0, nil
	}
	count := len(store.Pending)
	stop := output.StartSpinner("Pushing staged changes", palette.Spinner)
	defer stop()
	query := `mutation ($mediaId: Int!, $status: MediaListStatus!, $progress: Int, $score: Float, $notes: String) {
		SaveMediaListEntry(mediaId: $mediaId, status: $status, progress: $progress, score: $score, notes: $notes) { id status progress score }
	}`
	for _, entry := range store.Pending {
		variables := map[string]any{"mediaId": entry.ID, "status": entry.Status, "progress": entry.Progress, "score": entry.Score, "notes": entry.Notes}
		if _, err := client.Query(query, variables); err != nil {
			return 0, fmt.Errorf("push media %d: %w", entry.ID, err)
		}
	}
	store.Pending = nil
	store.PendingOriginals = nil
	if err := state.Save(path, store); err != nil {
		return 0, err
	}
	stop()
	return count, nil
}

// syncLists pushes staged edits before downloading a fresh anime and manga snapshot.
func syncLists(client *anilist.Client, path string, palette output.Palette) error {
	result, err := syncState(client, path, palette)
	if err != nil {
		return err
	}
	if palette.JSON {
		return output.JSONValue(result)
	}
	if result.Pushed == 0 {
		fmt.Println(palette.OK.Render("✓ No staged changes"))
	} else {
		fmt.Println(palette.OK.Render("✓ Staged changes pushed"))
	}
	fmt.Println(palette.OK.Render(fmt.Sprintf("✓ Downloaded local state for %s (%d anime, %d manga)", result.Pulled.User, result.Pulled.AnimeCount, result.Pulled.MangaCount)))
	return nil
}

// syncState pushes staged changes and then refreshes the cached AniList lists.
func syncState(client *anilist.Client, path string, palette output.Palette) (syncSummary, error) {
	pushed, err := pushPending(client, path, palette)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return syncSummary{}, err
		}
	}
	pulled, err := downloadLists(client, path, "", palette)
	if err != nil {
		return syncSummary{}, err
	}
	return syncSummary{Pushed: pushed, Pulled: pulled}, nil
}
