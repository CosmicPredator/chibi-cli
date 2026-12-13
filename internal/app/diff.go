package app

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
	"github.com/charmbracelet/lipgloss"
)

// showChanges prints every staged field beside its saved original value.
func showChanges(path string, palette output.Palette) error {
	store, err := state.Load(path)
	if err != nil {
		return err
	}
	if palette.JSON {
		changes := make([]map[string]any, 0, len(store.Pending))
		for i, staged := range store.Pending {
			original, available := pendingOriginal(store, i, staged)
			change := map[string]any{"entry": staged, "original_available": available}
			if available {
				change["original"] = original
			}
			changes = append(changes, change)
		}
		return output.JSONValue(changes)
	}
	if len(store.Pending) == 0 {
		fmt.Println(palette.Warn.Render("No staged local changes"))
		return nil
	}

	muted := lipgloss.NewStyle().Foreground(lipgloss.Color("#69737D"))
	for i, staged := range store.Pending {
		original, hasOriginal := pendingOriginal(store, i, staged)
		marker := "~"
		if hasOriginal && original.Deleted {
			marker = "+"
		}
		title := safeInline(staged.Title)
		if title == "" {
			title = fmt.Sprintf("media #%d", staged.ID)
		}
		heading := fmt.Sprintf("%s %s (#%d) · %s", marker, title, staged.ID, strings.ToLower(staged.Type))
		if marker == "+" {
			fmt.Println(palette.OK.Bold(true).Render(heading))
		} else {
			fmt.Println(palette.Warn.Bold(true).Render(heading))
		}
		if !hasOriginal {
			fmt.Println("  " + muted.Render("Original value unavailable; showing staged values only"))
			printStagedValues(staged, palette)
			fmt.Println()
			continue
		}
		if original.Deleted {
			printStagedValues(staged, palette)
			fmt.Println()
			continue
		}
		printChanged("Status", original.Status, staged.Status, palette)
		printChanged("Progress", strconv.Itoa(original.Progress), strconv.Itoa(staged.Progress), palette)
		printChanged("Score", strconv.FormatFloat(original.Score, 'f', -1, 64), strconv.FormatFloat(staged.Score, 'f', -1, 64), palette)
		printChanged("Notes", strconv.Quote(safeInline(original.Notes)), strconv.Quote(safeInline(staged.Notes)), palette)
		fmt.Println()
	}
	return nil
}

// pendingOriginal returns the saved snapshot when it matches the staged identity.
func pendingOriginal(store state.Store, index int, staged state.Entry) (state.Entry, bool) {
	if index >= len(store.PendingOriginals) {
		return state.Entry{}, false
	}
	original := store.PendingOriginals[index]
	if original.ID != staged.ID || original.Type != staged.Type {
		return state.Entry{}, false
	}
	return original, true
}

// printChanged renders one field transition and skips unchanged values.
func printChanged(label, before, after string, palette output.Palette) {
	if before == after {
		return
	}
	if strings.TrimSpace(before) == "" {
		before = "—"
	}
	if strings.TrimSpace(after) == "" {
		after = "—"
	}
	fmt.Printf("  %-9s %s %s %s\n", palette.Label.Render(label), palette.Bad.Render(before), lipgloss.NewStyle().Foreground(lipgloss.Color("#69737D")).Render("→"), palette.OK.Render(after))
}

// printStagedValues lists populated fields when no original snapshot exists.
func printStagedValues(entry state.Entry, palette output.Palette) {
	printChanged("Status", "", entry.Status, palette)
	if entry.Progress != 0 {
		printChanged("Progress", "", strconv.Itoa(entry.Progress), palette)
	}
	if entry.Score != 0 {
		printChanged("Score", "", strconv.FormatFloat(entry.Score, 'f', -1, 64), palette)
	}
	if entry.Notes != "" {
		printChanged("Notes", "", strconv.Quote(safeInline(entry.Notes)), palette)
	}
}

// safeInline replaces control characters before values are placed in headings.
func safeInline(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
}
