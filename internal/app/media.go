package app

import (
	"errors"
	"strings"

	"github.com/CosmicPredator/chibi/internal/anilist"
	"github.com/CosmicPredator/chibi/internal/output"
)

// mediaSearch queries AniList and renders search results or raw JSON.
func mediaSearch(client *anilist.Client, cmd MediaSearchCmd, palette output.Palette) error {
	if cmd.Limit < 1 || cmd.Limit > 50 {
		return errors.New("limit must be between 1 and 50")
	}
	query := `query ($search: String!, $type: MediaType!, $perPage: Int!) {
		Page(perPage: $perPage) { media(search: $search, type: $type, sort: SEARCH_MATCH) {
			id type title { romaji english native } format status episodes chapters averageScore siteUrl
		} }
	}`
	data, err := client.Query(query, map[string]any{"search": cmd.Term, "type": strings.ToUpper(string(cmd.Type)), "perPage": cmd.Limit})
	if err != nil {
		return err
	}
	if palette.JSON {
		return output.JSON(data, palette)
	}
	return output.MediaSearch(data, palette)
}

// mediaShow fetches one media record and renders its details or raw JSON.
func mediaShow(client *anilist.Client, cmd MediaShowCmd, palette output.Palette) error {
	if cmd.ID < 1 {
		return errors.New("media ID must be a positive integer")
	}
	query := `query ($id: Int!, $type: MediaType!) {
		Media(id: $id, type: $type) {
			id idMal type title { romaji english native } description(asHtml: false)
			format status episodes chapters volumes startDate { year month day } endDate { year month day }
			genres synonyms tags { name rank } studios(isMain: true) { nodes { name } } averageScore meanScore popularity favourites siteUrl
		}
	}`
	data, err := client.Query(query, map[string]any{"id": cmd.ID, "type": strings.ToUpper(string(cmd.Type))})
	if err != nil {
		return err
	}
	if palette.JSON {
		return output.JSON(data, palette)
	}
	return output.MediaDetails(data, palette)
}
