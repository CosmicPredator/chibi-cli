package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CosmicPredator/chibi/internal/anilist"
	"github.com/CosmicPredator/chibi/internal/config"
	"github.com/CosmicPredator/chibi/internal/state"
	"github.com/CosmicPredator/chibi/internal/version"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// mcpApp contains the shared resources used by Chibi's MCP tools and resources.
type mcpApp struct {
	statePath string
	client    *anilist.Client
	writeMu   sync.Mutex
}

// mcpListInput selects a cached media list and optional status filter.
type mcpListInput struct {
	Type   string `json:"type" jsonschema:"Media type: anime or manga"`
	Status string `json:"status,omitempty" jsonschema:"Optional list status filter"`
}

// mcpUpdateInput describes a local edit to a cached entry.
type mcpUpdateInput struct {
	Target    string   `json:"target" jsonschema:"AniList media ID or cached title"`
	Type      string   `json:"type,omitempty" jsonschema:"Media type: anime or manga; defaults to anime"`
	Status    string   `json:"status,omitempty" jsonschema:"New list status"`
	Progress  *int     `json:"progress,omitempty" jsonschema:"Absolute episode or chapter count"`
	Increment bool     `json:"increment,omitempty" jsonschema:"Increase current progress by one"`
	Score     *float64 `json:"score,omitempty" jsonschema:"New score from 0 to 100"`
	Notes     *string  `json:"notes,omitempty" jsonschema:"New list notes"`
}

// mcpGraphQLInput contains an AniList GraphQL document and variables.
type mcpGraphQLInput struct {
	Query     string         `json:"query" jsonschema:"GraphQL document"`
	Variables map[string]any `json:"variables,omitempty" jsonschema:"GraphQL variables object"`
	Mutation  bool           `json:"mutation,omitempty" jsonschema:"Explicitly allow a GraphQL mutation; requires authentication"`
}

// mcpSyncOutput reports the result of a local or remote state operation.
type mcpSyncOutput struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
	Count   int    `json:"count,omitempty"`
}

// mcpChangesOutput pairs staged entries with their saved originals.
type mcpChangesOutput struct {
	Pending   []state.Entry `json:"pending"`
	Originals []state.Entry `json:"originals"`
}

// mcpListOutput wraps cached entries in an MCP structured object.
type mcpListOutput struct {
	Entries []state.Entry `json:"entries"`
}

// mcpAuthOutput reports authentication state without exposing the token.
type mcpAuthOutput struct {
	Authenticated bool `json:"authenticated"`
}

// runMCP creates the Chibi MCP server and runs its stdio transport.
func runMCP(statePath string, _ config.Config, client *anilist.Client) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "chibi", Version: version.Version}, &mcp.ServerOptions{
		Instructions: "Chibi is an agent-ready local-first AniList client. Local tools edit SQLite state; push and sync apply staged changes remotely. Inspect changes before pushing when appropriate. AniList requests are paced to respect API limits.",
	})
	app := &mcpApp{statePath: statePath, client: client}
	app.register(server)
	return server.Run(context.Background(), &mcp.StdioTransport{})
}

// register installs all MCP tools, resources, and reusable prompts.
func (a *mcpApp) register(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "list_entries", Description: "Read cached anime or manga entries, optionally filtered by status."}, a.listEntries)
	mcp.AddTool(server, &mcp.Tool{Name: "stage_update", Description: "Stage a local list update by AniList ID or fuzzy-matched cached title. This does not contact AniList."}, a.stageUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "view_changes", Description: "Inspect staged changes with their saved original values."}, a.viewChanges)
	mcp.AddTool(server, &mcp.Tool{Name: "prune_changes", Description: "Discard staged edits and restore locally saved originals where available."}, a.pruneChanges)
	mcp.AddTool(server, &mcp.Tool{Name: "auth_status", Description: "Check whether Chibi has an AniList access token without revealing it."}, a.authStatus)
	mcp.AddTool(server, &mcp.Tool{Name: "pull", Description: "Download both AniList lists into the local SQLite cache; refuses to overwrite staged edits."}, a.pull)
	mcp.AddTool(server, &mcp.Tool{Name: "push", Description: "Apply staged list changes to AniList sequentially, respecting request pacing."}, a.push)
	mcp.AddTool(server, &mcp.Tool{Name: "sync", Description: "Push staged changes and then download fresh AniList list state."}, a.sync)
	mcp.AddTool(server, &mcp.Tool{Name: "anilist_graphql", Description: "Run an AniList GraphQL query. Set mutation=true explicitly for authenticated mutations."}, a.graphql)
	for _, resource := range []struct{ uri, name, description string }{
		{"chibi://state", "Local state summary", "Cached account name, last pull time, and entry counts."},
		{"chibi://list/anime", "Cached anime list", "All cached anime entries."},
		{"chibi://list/manga", "Cached manga list", "All cached manga entries."},
		{"chibi://changes", "Staged changes", "Staged entries and saved originals."},
	} {
		item := resource
		server.AddResource(&mcp.Resource{URI: item.uri, Name: item.name, Description: item.description, MIMEType: "application/json"}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return a.readResource(ctx, req, item.uri)
		})
	}
	server.AddPrompt(&mcp.Prompt{Name: "increment_progress", Description: "Safely increment one cached episode or chapter for a title.", Arguments: []*mcp.PromptArgument{{Name: "title", Description: "Anime or manga title", Required: true}, {Name: "type", Description: "anime or manga", Required: false}}}, a.incrementPrompt)
	server.AddPrompt(&mcp.Prompt{Name: "review_and_sync", Description: "Review staged changes and guide a deliberate sync."}, a.syncPrompt)
}

// listEntries returns one cached media collection.
func (a *mcpApp) listEntries(_ context.Context, _ *mcp.CallToolRequest, in mcpListInput) (*mcp.CallToolResult, mcpListOutput, error) {
	typ, err := normalizeMCPType(in.Type)
	if err != nil {
		return nil, mcpListOutput{}, err
	}
	store, err := state.Load(a.statePath)
	if err != nil {
		return nil, mcpListOutput{}, err
	}
	entries := state.Entries(&store, typ)
	if in.Status != "" && !strings.EqualFold(in.Status, "all") {
		status := strings.ToUpper(in.Status)
		filtered := make([]state.Entry, 0, len(entries))
		for _, entry := range entries {
			if entry.Status == status {
				filtered = append(filtered, entry)
			}
		}
		entries = filtered
	}
	if entries == nil {
		entries = []state.Entry{}
	}
	return nil, mcpListOutput{Entries: entries}, nil
}

// stageUpdate applies a validated local list edit and saves it to SQLite.
func (a *mcpApp) stageUpdate(_ context.Context, _ *mcp.CallToolRequest, in mcpUpdateInput) (*mcp.CallToolResult, state.Entry, error) {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()

	typ, err := normalizeMCPType(in.Type)
	if err != nil {
		return nil, state.Entry{}, err
	}
	if in.Target == "" {
		return nil, state.Entry{}, errors.New("target is required")
	}
	if in.Increment && in.Progress != nil {
		return nil, state.Entry{}, errors.New("increment cannot be combined with absolute progress")
	}
	if in.Progress != nil && *in.Progress < 0 {
		return nil, state.Entry{}, errors.New("progress cannot be negative")
	}
	if in.Score != nil && (*in.Score < 0 || *in.Score > 100) {
		return nil, state.Entry{}, errors.New("score must be between 0 and 100")
	}
	if in.Status == "" && in.Progress == nil && !in.Increment && in.Score == nil && in.Notes == nil {
		return nil, state.Entry{}, errors.New("provide at least one field to update")
	}
	var status *ListStatus
	if in.Status != "" {
		value := strings.ToUpper(in.Status)
		if !validMCPStatus(value) {
			return nil, state.Entry{}, fmt.Errorf("unsupported list status %q", in.Status)
		}
		parsed := ListStatus(value)
		status = &parsed
	}
	store, err := state.Load(a.statePath)
	if err != nil {
		return nil, state.Entry{}, err
	}
	entries := state.Entries(&store, typ)
	target := strings.TrimSpace(in.Target)
	id, parseErr := strconv.Atoi(target)
	idx := -1
	if parseErr == nil {
		for i := range entries {
			if entries[i].ID == id {
				idx = i
				break
			}
		}
	} else {
		match, matchErr := matchCachedTitle(target, entries)
		if matchErr != nil {
			return nil, state.Entry{}, matchErr
		}
		id = match.ID
		for i := range entries {
			if entries[i].ID == id {
				idx = i
				break
			}
		}
	}
	if idx < 0 {
		if parseErr != nil {
			return nil, state.Entry{}, fmt.Errorf("%q is not in the local cache; pull first", target)
		}
		if id < 1 {
			return nil, state.Entry{}, errors.New("media ID must be positive")
		}
		if in.Increment {
			return nil, state.Entry{}, errors.New("cannot increment an entry missing from the local cache")
		}
		if status == nil {
			return nil, state.Entry{}, errors.New("status is required when adding an uncached entry")
		}
		entries = append(entries, state.Entry{ID: id, Type: strings.ToUpper(typ)})
		idx = len(entries) - 1
	}
	var original *state.Entry
	if idx < len(state.Entries(&store, typ)) {
		previous := entries[idx]
		original = &previous
	}
	entry := entries[idx]
	if status != nil {
		entry.Status = string(*status)
	}
	if in.Progress != nil {
		entry.Progress = *in.Progress
	}
	if in.Increment {
		if entry.Total > 0 && entry.Progress >= entry.Total {
			return nil, state.Entry{}, fmt.Errorf("progress is already at total (%d)", entry.Total)
		}
		entry.Progress++
	}
	if in.Score != nil {
		entry.Score = *in.Score
	}
	if in.Notes != nil {
		entry.Notes = *in.Notes
	}
	entries[idx] = entry
	state.SetEntries(&store, typ, entries)
	state.Stage(&store, entry, original)
	if err := state.Save(a.statePath, store); err != nil {
		return nil, state.Entry{}, err
	}
	return nil, entry, nil
}

// viewChanges returns staged entries paired with any known originals.
func (a *mcpApp) viewChanges(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpChangesOutput, error) {
	store, err := state.Load(a.statePath)
	if err != nil {
		return nil, mcpChangesOutput{}, err
	}
	if store.Pending == nil {
		store.Pending = []state.Entry{}
	}
	if store.PendingOriginals == nil {
		store.PendingOriginals = []state.Entry{}
	}
	return nil, mcpChangesOutput{Pending: store.Pending, Originals: store.PendingOriginals}, nil
}

// pruneChanges clears staged edits and restores originals in the local snapshot.
func (a *mcpApp) pruneChanges(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpSyncOutput, error) {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()

	store, err := state.Load(a.statePath)
	if err != nil {
		return nil, mcpSyncOutput{}, err
	}
	count, unrestored := state.PrunePending(&store)
	if count > 0 {
		if err := state.Save(a.statePath, store); err != nil {
			return nil, mcpSyncOutput{}, err
		}
	}
	message := "No staged changes"
	if count > 0 {
		message = fmt.Sprintf("Pruned %d staged entries; %d lacked saved originals", count, unrestored)
	}
	return nil, mcpSyncOutput{OK: true, Message: message, Count: count}, nil
}

// authStatus reports authentication state without returning credentials.
func (a *mcpApp) authStatus(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpAuthOutput, error) {
	return nil, mcpAuthOutput{Authenticated: a.client.Token != ""}, nil
}

// graphql executes a paced AniList query or explicitly requested mutation.
func (a *mcpApp) graphql(_ context.Context, _ *mcp.CallToolRequest, in mcpGraphQLInput) (*mcp.CallToolResult, map[string]any, error) {
	doc := strings.TrimSpace(in.Query)
	if doc == "" {
		return nil, nil, errors.New("GraphQL query is required")
	}
	isMutation := containsMutationOperation(doc)
	if isMutation != in.Mutation {
		return nil, nil, errors.New("set mutation=true for mutations; mutation=true requires a mutation document")
	}
	if isMutation && a.client.Token == "" {
		return nil, nil, errors.New("authentication required: run chibi auth login")
	}
	if isMutation {
		a.writeMu.Lock()
		defer a.writeMu.Unlock()
	}
	data, err := a.client.Query(doc, in.Variables)
	if err != nil {
		return nil, nil, err
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, nil, err
	}
	return nil, decoded, nil
}

// containsMutationOperation identifies GraphQL mutation operations while
// ignoring comments and quoted strings, including documents with several ops.
func containsMutationOperation(document string) bool {
	for i := 0; i < len(document); {
		switch document[i] {
		case '#':
			for i < len(document) && document[i] != '\n' {
				i++
			}
		case '"':
			i++
			for i < len(document) {
				if document[i] == '\\' {
					i += 2
					continue
				}
				if document[i] == '"' {
					i++
					break
				}
				i++
			}
		default:
			if isGraphQLNameStart(document[i]) {
				start := i
				for i < len(document) && isGraphQLNameContinue(document[i]) {
					i++
				}
				if document[start:i] == "mutation" {
					j := skipGraphQLIgnored(document, i)
					if j < len(document) && isGraphQLNameStart(document[j]) {
						for j < len(document) && isGraphQLNameContinue(document[j]) {
							j++
						}
						j = skipGraphQLIgnored(document, j)
					}
					if j < len(document) && (document[j] == '(' || document[j] == '{') {
						return true
					}
				}
				continue
			}
			i++
		}
	}
	return false
}

// skipGraphQLIgnored advances past GraphQL whitespace, commas, and comments.
func skipGraphQLIgnored(document string, index int) int {
	for index < len(document) {
		switch document[index] {
		case ' ', '\t', '\r', '\n', ',':
			index++
		case '#':
			for index < len(document) && document[index] != '\n' {
				index++
			}
		default:
			return index
		}
	}
	return index
}

// isGraphQLNameStart reports whether a byte can begin a GraphQL name.
func isGraphQLNameStart(value byte) bool {
	return value == '_' || value >= 'A' && value <= 'Z' || value >= 'a' && value <= 'z'
}

// isGraphQLNameContinue reports whether a byte can continue a GraphQL name.
func isGraphQLNameContinue(value byte) bool {
	return isGraphQLNameStart(value) || value >= '0' && value <= '9'
}

// pull downloads both user lists and replaces the local snapshot when clean.
func (a *mcpApp) pull(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpSyncOutput, error) {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()

	store, err := pullState(a.client, a.statePath, "")
	if err != nil {
		return nil, mcpSyncOutput{}, err
	}
	return nil, mcpSyncOutput{OK: true, Message: fmt.Sprintf("Downloaded %s: %d anime, %d manga", store.User, len(store.Anime), len(store.Manga)), Count: len(store.Anime) + len(store.Manga)}, nil
}

// push applies all staged edits to AniList in sequence.
func (a *mcpApp) push(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpSyncOutput, error) {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()

	count, err := pushState(a.client, a.statePath)
	if err != nil {
		return nil, mcpSyncOutput{}, err
	}
	return nil, mcpSyncOutput{OK: true, Message: fmt.Sprintf("Pushed %d staged entries", count), Count: count}, nil
}

// sync pushes staged changes before downloading fresh AniList state.
func (a *mcpApp) sync(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mcpSyncOutput, error) {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()

	count, err := pushState(a.client, a.statePath)
	if err != nil {
		return nil, mcpSyncOutput{}, err
	}
	store, err := pullState(a.client, a.statePath, "")
	if err != nil {
		return nil, mcpSyncOutput{}, err
	}
	return nil, mcpSyncOutput{OK: true, Message: fmt.Sprintf("Pushed %d changes and downloaded %s (%d anime, %d manga)", count, store.User, len(store.Anime), len(store.Manga)), Count: count}, nil
}

// readResource returns one of the supported cached-state JSON resources.
func (a *mcpApp) readResource(_ context.Context, req *mcp.ReadResourceRequest, uri string) (*mcp.ReadResourceResult, error) {
	store, err := state.Load(a.statePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if store.Anime == nil {
		store.Anime = []state.Entry{}
	}
	if store.Manga == nil {
		store.Manga = []state.Entry{}
	}
	if store.Pending == nil {
		store.Pending = []state.Entry{}
	}
	if store.PendingOriginals == nil {
		store.PendingOriginals = []state.Entry{}
	}
	var value any
	switch uri {
	case "chibi://state":
		value = map[string]any{"user": store.User, "pulled_at": store.PulledAt, "anime_count": len(store.Anime), "manga_count": len(store.Manga), "pending_count": len(store.Pending)}
	case "chibi://list/anime":
		value = store.Anime
	case "chibi://list/manga":
		value = store.Manga
	case "chibi://changes":
		value = map[string]any{"pending": store.Pending, "originals": store.PendingOriginals}
	default:
		return nil, mcp.ResourceNotFoundError(req.Params.URI)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "application/json", Text: string(data)}}}, nil
}

// incrementPrompt creates a reusable prompt for a one-episode or one-chapter update.
func (a *mcpApp) incrementPrompt(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	title := req.Params.Arguments["title"]
	typ := req.Params.Arguments["type"]
	if typ == "" {
		typ = "anime"
	}
	return promptResult(fmt.Sprintf("For %q (%s), inspect the cached entry with list_entries, confirm the match, then stage_update with increment=true and type=%q. Report the new progress. Do not push unless explicitly asked.", title, typ, typ)), nil
}

// syncPrompt creates a cautious prompt for reviewing and applying staged changes.
func (a *mcpApp) syncPrompt(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
	return promptResult("Call view_changes and summarize each staged change with its original value. Ask for confirmation before calling push or sync. If approved, apply staged changes and report any errors or partial outcomes."), nil
}

// promptResult wraps reusable guidance in a user-role MCP prompt message.
func promptResult(text string) *mcp.GetPromptResult {
	return &mcp.GetPromptResult{Messages: []*mcp.PromptMessage{{Role: mcp.Role("user"), Content: &mcp.TextContent{Text: text}}}}
}

// normalizeMCPType validates and canonicalizes an MCP media type.
func normalizeMCPType(value string) (string, error) {
	if value == "" {
		value = "anime"
	}
	value = strings.ToLower(value)
	if value != "anime" && value != "manga" {
		return "", fmt.Errorf("type must be anime or manga, got %q", value)
	}
	return value, nil
}

// validMCPStatus reports whether status is an AniList list status.
func validMCPStatus(value string) bool {
	switch value {
	case "CURRENT", "PLANNING", "COMPLETED", "DROPPED", "PAUSED", "REPEATING":
		return true
	}
	return false
}

// pullState downloads both user lists and persists the resulting snapshot.
func pullState(client *anilist.Client, path, user string) (state.Store, error) {
	if client.Token == "" {
		return state.Store{}, errors.New("authentication required: run chibi auth login")
	}
	store, err := state.Load(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return state.Store{}, err
	}
	if len(store.Pending) > 0 {
		return state.Store{}, errors.New("local changes are staged; push or prune them before pulling")
	}
	if user == "" {
		data, err := client.Query(`query { Viewer { name } }`, nil)
		if err != nil {
			return state.Store{}, err
		}
		var viewer struct {
			Viewer struct {
				Name string `json:"name"`
			} `json:"Viewer"`
		}
		if err := json.Unmarshal(data, &viewer); err != nil {
			return state.Store{}, err
		}
		user = viewer.Viewer.Name
		if user == "" {
			return state.Store{}, errors.New("AniList did not return a viewer name")
		}
	}
	query := `query ($type: MediaType!, $userName: String!) { MediaListCollection(userName: $userName, type: $type) { lists { entries { status progress score notes media { id type format episodes chapters title { romaji english } nextAiringEpisode { episode airingAt } } } } } }`
	for _, mediaType := range []string{"ANIME", "MANGA"} {
		data, err := client.Query(query, map[string]any{"userName": user, "type": mediaType})
		if err != nil {
			return state.Store{}, err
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
							ID       int    `json:"id"`
							Format   string `json:"format"`
							Episodes int    `json:"episodes"`
							Chapters int    `json:"chapters"`
							Next     struct {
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
			return state.Store{}, err
		}
		entries := make([]state.Entry, 0)
		for _, list := range response.MediaListCollection.Lists {
			for _, item := range list.Entries {
				title := item.Media.Title.English
				if title == "" {
					title = item.Media.Title.Romaji
				}
				total := item.Media.Episodes
				if mediaType == "MANGA" {
					total = item.Media.Chapters
				}
				entries = append(entries, state.Entry{ID: item.Media.ID, Title: title, Type: mediaType, Format: item.Media.Format, Status: item.Status, Progress: item.Progress, Total: total, NextEpisode: item.Media.Next.Episode, AiringAt: item.Media.Next.AiringAt, Score: item.Score, Notes: item.Notes})
			}
		}
		state.SetEntries(&store, strings.ToLower(mediaType), entries)
	}
	store.User = user
	store.PulledAt = time.Now()
	store.Pending = nil
	store.PendingOriginals = nil
	if err := state.Save(path, store); err != nil {
		return state.Store{}, err
	}
	return store, nil
}

// pushState applies pending entries sequentially and clears them after full success.
func pushState(client *anilist.Client, path string) (int, error) {
	if client.Token == "" {
		return 0, errors.New("authentication required: run chibi auth login")
	}
	store, err := state.Load(path)
	if err != nil {
		return 0, err
	}
	count := len(store.Pending)
	if count == 0 {
		return 0, nil
	}
	query := `mutation ($mediaId: Int!, $status: MediaListStatus!, $progress: Int, $score: Float, $notes: String) { SaveMediaListEntry(mediaId: $mediaId, status: $status, progress: $progress, score: $score, notes: $notes) { id status progress score } }`
	for _, entry := range store.Pending {
		vars := map[string]any{"mediaId": entry.ID, "status": entry.Status, "progress": entry.Progress, "score": entry.Score, "notes": entry.Notes}
		if _, err := client.Query(query, vars); err != nil {
			return 0, fmt.Errorf("push media %d: %w", entry.ID, err)
		}
	}
	store.Pending = nil
	store.PendingOriginals = nil
	if err := state.Save(path, store); err != nil {
		return 0, err
	}
	return count, nil
}
