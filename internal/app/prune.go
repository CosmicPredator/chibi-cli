package app

import (
	"fmt"

	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
)

// prune clears staged edits and restores saved local values when available.
func prune(path string, palette output.Palette) error {
	store, err := state.Load(path)
	if err != nil {
		return err
	}
	count, unrestored := state.PrunePending(&store)
	if palette.JSON && count == 0 {
		return output.JSONValue(map[string]any{"pruned": 0, "unrestored": 0})
	}
	if count == 0 {
		fmt.Println(palette.Warn.Render("No staged local changes to prune"))
		return nil
	}
	if err := state.Save(path, store); err != nil {
		return err
	}
	if palette.JSON {
		return output.JSONValue(map[string]any{"pruned": count, "unrestored": unrestored})
	}
	fmt.Printf("%s Cleared %d staged entr%s\n", palette.OK.Render("✓ Pruned local changes:"), count, plural(count, "y", "ies"))
	if unrestored > 0 {
		fmt.Printf("%s %d older entr%s had no saved original values; run `chibi pull` to refresh the local cache.\n", palette.Warn.Render("! Cache refresh needed:"), unrestored, plural(unrestored, "y", "ies"))
	}
	return nil
}

// plural selects the singular or plural suffix for a count.
func plural(count int, singular, pluralForm string) string {
	if count == 1 {
		return singular
	}
	return pluralForm
}
