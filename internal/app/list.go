package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
)

// stageListEdit resolves an ID or fuzzy title and stages the requested fields.
func stageListEdit(path string, cmd ListSetCmd, palette output.Palette) error {
	store, err := state.Load(path)
	if err != nil {
		return err
	}
	if cmd.Progress != nil && *cmd.Progress < 0 {
		return errors.New("progress cannot be negative")
	}
	if cmd.Increment && cmd.Progress != nil {
		return errors.New("--increment cannot be combined with --progress")
	}
	if cmd.Score != nil && (*cmd.Score < 0 || *cmd.Score > 100) {
		return errors.New("score must be between 0 and 100")
	}
	mediaType := strings.ToLower(string(cmd.Type))
	entries := state.Entries(&store, mediaType)
	var original *state.Entry
	target := strings.TrimSpace(strings.Join(cmd.Target, " "))
	if target == "" {
		return errors.New("provide a media ID or cached title")
	}
	id, parseErr := strconv.Atoi(target)
	index := -1
	if parseErr == nil {
		if id < 1 {
			return errors.New("media ID must be a positive integer")
		}
		for i := range entries {
			if entries[i].ID == id {
				index = i
				copy := entries[i]
				original = &copy
				break
			}
		}
	} else {
		match, err := matchCachedTitle(target, entries)
		if err != nil {
			return err
		}
		id = match.ID
		for i := range entries {
			if entries[i].ID == id {
				index = i
				copy := entries[i]
				original = &copy
				break
			}
		}
	}
	if index < 0 {
		if cmd.Increment {
			return errors.New("cannot increment progress for an entry that is not in the local cache; run chibi pull first")
		}
		if cmd.Status == nil {
			return errors.New("--status is required when adding a new entry")
		}
		entries = append(entries, state.Entry{ID: id, Type: strings.ToUpper(mediaType)})
		index = len(entries) - 1
	}
	if cmd.Status != nil {
		entries[index].Status = strings.ToUpper(string(*cmd.Status))
	}
	if cmd.Progress != nil {
		entries[index].Progress = *cmd.Progress
	}
	if cmd.Increment {
		if entries[index].Total > 0 && entries[index].Progress >= entries[index].Total {
			return fmt.Errorf("progress is already at the total (%d)", entries[index].Total)
		}
		entries[index].Progress++
	}
	if cmd.Status == nil && cmd.Progress == nil && !cmd.Increment && cmd.Score == nil && cmd.Notes == nil {
		return errors.New("specify a field to change, such as --increment or --status")
	}
	if cmd.Score != nil {
		entries[index].Score = *cmd.Score
	}
	if cmd.Notes != nil {
		entries[index].Notes = *cmd.Notes
	}
	state.SetEntries(&store, mediaType, entries)
	state.Stage(&store, entries[index], original)
	if err := state.Save(path, store); err != nil {
		return err
	}
	if palette.JSON {
		result := map[string]any{"staged": true, "entry": entries[index]}
		if cmd.Increment {
			result["incremented_by"] = 1
		}
		return output.JSONValue(result)
	}
	label := entries[index].Title
	if label == "" {
		label = fmt.Sprintf("media #%d", entries[index].ID)
	}
	fmt.Printf("%s %s (#%d)\n", palette.OK.Render("✓ Change staged locally for"), label, entries[index].ID)
	if cmd.Increment {
		unit := "episode"
		if mediaType == "manga" {
			unit = "chapter"
		}
		fmt.Printf("  %s %d → %d (%s)\n", palette.Label.Render("Progress"), entries[index].Progress-1, entries[index].Progress, unit)
	}
	return nil
}
