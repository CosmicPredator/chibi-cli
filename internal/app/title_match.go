package app

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/CosmicPredator/chibi/internal/state"
)

// titleCandidate pairs a cached record with its normalized-title similarity.
type titleCandidate struct {
	entry state.Entry
	score float64
}

// matchCachedTitle chooses a clear fuzzy match or reports ambiguity/suggestions.
func matchCachedTitle(query string, entries []state.Entry) (state.Entry, error) {
	needle := normalizeTitle(query)
	if needle == "" {
		return state.Entry{}, fmt.Errorf("title %q has no searchable characters", query)
	}
	candidates := make([]titleCandidate, 0, len(entries))
	for _, entry := range entries {
		if strings.TrimSpace(entry.Title) == "" {
			continue
		}
		candidates = append(candidates, titleCandidate{entry: entry, score: titleSimilarity(needle, normalizeTitle(entry.Title))})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return strings.ToLower(candidates[i].entry.Title) < strings.ToLower(candidates[j].entry.Title)
		}
		return candidates[i].score > candidates[j].score
	})
	if len(candidates) == 0 || candidates[0].score < 0.58 {
		return state.Entry{}, fmt.Errorf("no close cached title match for %q; try `chibi ls --search %q`", query, query)
	}
	if len(candidates) > 1 && candidates[0].score-candidates[1].score < 0.08 {
		matches := make([]string, 0, 3)
		for _, candidate := range candidates[:min(3, len(candidates))] {
			if candidate.score < 0.58 {
				break
			}
			matches = append(matches, fmt.Sprintf("%s (#%d)", candidate.entry.Title, candidate.entry.ID))
		}
		return state.Entry{}, fmt.Errorf("title %q matches multiple cached entries: %s; use an ID", query, strings.Join(matches, ", "))
	}
	return candidates[0].entry, nil
}

// normalizeTitle folds case and punctuation into comparable word sequences.
func normalizeTitle(value string) string {
	var builder strings.Builder
	space := false
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if space && builder.Len() > 0 {
				builder.WriteByte(' ')
			}
			builder.WriteRune(r)
			space = false
		} else {
			space = true
		}
	}
	return builder.String()
}

// titleSimilarity estimates normalized edit similarity with a partial-match boost.
func titleSimilarity(a, b string) float64 {
	if a == b {
		return 1
	}
	ar, br := []rune(a), []rune(b)
	longest := max(len(ar), len(br))
	if longest == 0 {
		return 0
	}
	distance := runeLevenshtein(ar, br)
	score := 1 - float64(distance)/float64(longest)
	if (len(ar) >= 3 && strings.Contains(a, b)) || (len(br) >= 3 && strings.Contains(b, a)) {
		// Partial title queries should be useful while still ranking exact titles first.
		score = maxFloat(score, 0.72+0.27*float64(min(len(ar), len(br)))/float64(longest))
	}
	return score
}

// runeLevenshtein computes edit distance without splitting Unicode code points.
func runeLevenshtein(a, b []rune) int {
	previous := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i, left := range a {
		current := make([]int, len(b)+1)
		current[0] = i + 1
		for j, right := range b {
			cost := 0
			if left != right {
				cost = 1
			}
			current[j+1] = min(current[j]+1, min(previous[j+1]+1, previous[j]+cost))
		}
		previous = current
	}
	return previous[len(b)]
}

// maxFloat returns the greater of the two values.
func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
