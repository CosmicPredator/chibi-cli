package app

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
)

// showList loads, filters, sorts, and displays one cached media list.
func showList(path string, cmd ListShowCmd, palette output.Palette) error {
	if cmd.Limit < 0 {
		return fmt.Errorf("limit cannot be negative")
	}
	if cmd.MinScore != nil && cmd.MaxScore != nil && *cmd.MinScore > *cmd.MaxScore {
		return fmt.Errorf("minimum score cannot exceed maximum score")
	}
	if cmd.MinProgress != nil && cmd.MaxProgress != nil && *cmd.MinProgress > *cmd.MaxProgress {
		return fmt.Errorf("minimum progress cannot exceed maximum progress")
	}
	if cmd.MinScore != nil && (*cmd.MinScore < 0 || *cmd.MinScore > 100) {
		return fmt.Errorf("score filters must be between 0 and 100")
	}
	if cmd.MaxScore != nil && (*cmd.MaxScore < 0 || *cmd.MaxScore > 100) {
		return fmt.Errorf("score filters must be between 0 and 100")
	}
	if cmd.MinProgress != nil && *cmd.MinProgress < 0 {
		return fmt.Errorf("minimum progress cannot be negative")
	}
	if cmd.MaxProgress != nil && *cmd.MaxProgress < 0 {
		return fmt.Errorf("maximum progress cannot be negative")
	}
	entries, err := state.ListEntries(path, strings.ToLower(string(cmd.Type)), strings.ToUpper(string(cmd.Status)))
	if err != nil {
		return err
	}
	entries = filterEntries(entries, cmd)
	if palette.JSON {
		return output.ListJSON(entries)
	}
	output.List(entries, palette)
	return nil
}

// filterEntries applies local filters, relevance ranking, sorting, and limit.
func filterEntries(entries []state.Entry, cmd ListShowCmd) []state.Entry {
	filtered := make([]state.Entry, 0, len(entries))
	matchScores := make(map[int]float64, len(entries))
	needle := strings.ToLower(strings.TrimSpace(cmd.Search))
	for _, entry := range entries {
		if strings.ToUpper(string(cmd.Status)) != string(StatusAll) && entry.Status != strings.ToUpper(string(cmd.Status)) {
			continue
		}
		if needle != "" {
			score := titleSimilarity(normalizeTitle(needle), normalizeTitle(entry.Title))
			if score < 0.58 {
				continue
			}
			matchScores[entry.ID] = score
		}
		if cmd.MinScore != nil && entry.Score < *cmd.MinScore {
			continue
		}
		if cmd.MaxScore != nil && entry.Score > *cmd.MaxScore {
			continue
		}
		if cmd.MinProgress != nil && entry.Progress < *cmd.MinProgress {
			continue
		}
		if cmd.MaxProgress != nil && entry.Progress > *cmd.MaxProgress {
			continue
		}
		filtered = append(filtered, entry)
	}
	switch strings.ToUpper(string(cmd.Sort)) {
	case "DEFAULT":
		if needle != "" {
			sort.SliceStable(filtered, func(i, j int) bool {
				return matchScores[filtered[i].ID] > matchScores[filtered[j].ID]
			})
		}
	case "TITLE":
		sort.SliceStable(filtered, func(i, j int) bool { return strings.ToLower(filtered[i].Title) < strings.ToLower(filtered[j].Title) })
	case "PROGRESS":
		sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Progress > filtered[j].Progress })
	case "SCORE":
		sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Score > filtered[j].Score })
	case "NEXT_EPISODE":
		now := time.Now().Unix()
		sort.SliceStable(filtered, func(i, j int) bool {
			a, b := filtered[i].AiringAt, filtered[j].AiringAt
			if a <= now {
				a = 0
			}
			if b <= now {
				b = 0
			}
			if a == 0 {
				return false
			}
			if b == 0 {
				return true
			}
			return a < b
		})
	}
	if cmd.Limit > 0 && len(filtered) > cmd.Limit {
		filtered = filtered[:cmd.Limit]
	}
	return filtered
}
