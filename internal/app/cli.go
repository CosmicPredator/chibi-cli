// Package app defines Chibi's CLI, terminal help, and command workflows.
package app

import "github.com/alecthomas/kong"

// The command structs are kept separate from command behavior so Kong's CLI
// shape stays easy to scan as AniList features are added.
// MediaType selects the AniList media collection used by a command.
type MediaType string

const (
	// MediaAnime selects anime entries.
	MediaAnime MediaType = "ANIME"
	// MediaManga selects manga entries.
	MediaManga MediaType = "MANGA"
)

// ListStatus is an AniList media-list status accepted by list commands.
type ListStatus string

// ListSort selects the local ordering used when displaying entries.
type ListSort string

const (
	// StatusCurrent means currently watching or reading.
	StatusCurrent ListStatus = "CURRENT"
	// StatusPlanning means planned to watch or read.
	StatusPlanning ListStatus = "PLANNING"
	// StatusCompleted means finished.
	StatusCompleted ListStatus = "COMPLETED"
	// StatusDropped means stopped before finishing.
	StatusDropped ListStatus = "DROPPED"
	// StatusPaused means temporarily paused.
	StatusPaused ListStatus = "PAUSED"
	// StatusRepeating means rewatching or rereading.
	StatusRepeating ListStatus = "REPEATING"
	// StatusAll disables local status filtering.
	StatusAll ListStatus = "ALL"
)

// CLI is the root Kong command tree for Chibi.
type CLI struct {
	Version    kong.VersionFlag `help:"Print version information and quit"`
	Auth       AuthCmd          `cmd:"" help:"Sign in to AniList and manage your session"`
	Query      QueryCmd         `cmd:"" aliases:"gql" help:"Run a custom AniList GraphQL query or mutation"`
	Media      MediaCmd         `cmd:"" help:"Search for anime and manga or inspect a title"`
	List       ListCmd          `cmd:"" help:"View cached entries and stage list changes"`
	Update     ListSetCmd       `cmd:"" aliases:"up" help:"Stage a list update by ID or cached title"`
	Ls         ListShowCmd      `cmd:"" aliases:"watch,watching" help:"Show cached list entries (defaults to currently watching anime)"`
	Pull       PullCmd          `cmd:"" aliases:"fetch" help:"Download your AniList entries into local state"`
	Status     StatusCmd        `cmd:"" help:"Show local state and pending changes"`
	Diff       DiffCmd          `cmd:"" aliases:"changes" help:"View staged local changes"`
	Push       PushCmd          `cmd:"" aliases:"publish" help:"Apply staged changes to AniList"`
	Sync       SyncCmd          `cmd:"" aliases:"refresh" help:"Push staged changes, then download fresh state"`
	Prune      PruneCmd         `cmd:"" aliases:"discard,reset" help:"Discard staged local changes and restore the saved entries"`
	Theme      ThemeCmd         `cmd:"" help:"Manage terminal theme colors"`
	Man        ManCmd           `cmd:"" help:"Print or write the chibi manual"`
	Completion CompletionCmd    `cmd:"" help:"Generate shell completion scripts"`
	MCP        MCPCmd           `cmd:"" help:"Start the agent-ready MCP server over stdio"`
}

// AuthCmd groups commands for managing the AniList session.
type AuthCmd struct {
	Login  AuthLoginCmd  `cmd:"" help:"Authorize with AniList and sync your lists"`
	Logout AuthLogoutCmd `cmd:"" help:"Clear the saved AniList token"`
	Status AuthStatusCmd `cmd:"" help:"Check whether an AniList token is configured"`
}

// AuthLoginCmd starts AniList's authorization-code flow.
type AuthLoginCmd struct{}

// AuthLogoutCmd clears the saved AniList access token.
type AuthLogoutCmd struct{}

// AuthStatusCmd reports whether an access token is configured.
type AuthStatusCmd struct{}

// QueryCmd contains a user-supplied GraphQL document and optional variables.
type QueryCmd struct {
	GraphQL string `arg:""`
	Vars    string `help:"JSON object of GraphQL variables"`
	Mutate  bool   `help:"This operation is a mutation"`
}

// MediaCmd groups remote search and detail commands.
type MediaCmd struct {
	Search MediaSearchCmd `cmd:"" aliases:"find" help:"Search AniList for anime or manga"`
	Show   MediaShowCmd   `cmd:"" aliases:"info" help:"Show detailed information for a media ID"`
}

// MediaSearchCmd defines filters for searching AniList media.
type MediaSearchCmd struct {
	Term  string    `arg:""`
	Type  MediaType `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
	Limit int       `default:"10"`
	JSON  bool      `short:"j" aliases:"raw" help:"Print raw JSON instead of the styled result list"`
}

// MediaShowCmd defines the media ID and type for a detail lookup.
type MediaShowCmd struct {
	ID   int       `arg:""`
	Type MediaType `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
	JSON bool      `short:"j" aliases:"raw" help:"Print raw JSON instead of the styled detail view"`
}

// ListCmd groups local list display and staged-edit commands.
type ListCmd struct {
	Set  ListSetCmd  `cmd:"" aliases:"edit,stage" help:"Stage changes to a cached entry"`
	Show ListShowCmd `cmd:"" aliases:"ls,view" help:"Show cached entries with filters"`
}

// ListSetCmd describes a staged change addressed by ID or cached title.
type ListSetCmd struct {
	Target    []string    `arg:"" name:"ID-OR-TITLE" help:"AniList media ID or title in your cached list (multiple words accepted)"`
	Status    *ListStatus `enum:"CURRENT,PLANNING,COMPLETED,DROPPED,PAUSED,REPEATING,current,planning,completed,dropped,paused,repeating" short:"s" aliases:"state" help:"Set list status (leave unset to keep the current status)"`
	Progress  *int        `short:"p" aliases:"episode" help:"Set episode or chapter progress to this absolute value"`
	Increment bool        `short:"i" aliases:"one" help:"Increase cached episode or chapter progress by one"`
	Score     *float64    `short:"r" aliases:"rating"`
	Notes     *string     `short:"n" aliases:"note"`
	Type      MediaType   `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
}

// ListShowCmd describes local list filters, sorting, and output format.
type ListShowCmd struct {
	Type        MediaType  `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind" help:"List anime or manga (case-insensitive)"`
	Status      ListStatus `default:"CURRENT" enum:"CURRENT,PLANNING,COMPLETED,DROPPED,PAUSED,REPEATING,ALL,current,planning,completed,dropped,paused,repeating,all" short:"s" aliases:"state" help:"Filter by list status (default CURRENT; values ignore case)"`
	Search      string     `short:"q" aliases:"title" help:"Fuzzy-match a title, including minor typos"`
	MinScore    *float64   `short:"m" help:"Minimum score filter"`
	MaxScore    *float64   `short:"M" help:"Maximum score filter"`
	MinProgress *int       `short:"p" help:"Minimum episode or chapter progress"`
	MaxProgress *int       `short:"P" help:"Maximum episode or chapter progress"`
	Sort        ListSort   `default:"DEFAULT" enum:"DEFAULT,TITLE,PROGRESS,SCORE,NEXT_EPISODE,default,title,progress,score,next_episode" short:"o" aliases:"order" help:"Sort the local results"`
	Limit       int        `default:"0" short:"n" aliases:"count" help:"Maximum number of results (0 means no limit)"`
	JSON        bool       `short:"j" aliases:"raw" help:"Print raw JSON instead of the styled table"`
}

// PullCmd optionally selects an AniList username to download.
type PullCmd struct {
	User string `help:"AniList username (defaults to authenticated account)"`
}

// StatusCmd displays local database and pending-change metadata.
type StatusCmd struct{}

// DiffCmd displays pending changes alongside saved originals.
type DiffCmd struct{}

// PushCmd sends pending local changes to AniList.
type PushCmd struct{}

// SyncCmd pushes pending changes before downloading fresh state.
type SyncCmd struct{}

// PruneCmd clears pending changes and restores known original values.
type PruneCmd struct{}

// ThemeCmd groups theme listing and updates.
type ThemeCmd struct {
	List ThemeListCmd `cmd:"" help:"List configured theme colors"`
	Set  ThemeSetCmd  `cmd:"" help:"Set a theme color"`
}

// ThemeListCmd displays all configured semantic colors.
type ThemeListCmd struct{}

// ThemeSetCmd sets one configured semantic color.
type ThemeSetCmd struct {
	Key   string `arg:"" help:"Theme key (primary, success, warning, error, table_header, table_id, table_format, table_metric, table_repeating, key_text, value_text, spinner)"`
	Color string `arg:"" help:"Color value"`
}

// ManCmd prints the generated manual or writes it to a file.
type ManCmd struct {
	Output string `help:"Write the man page to this path"`
}

// CompletionCmd selects a shell completion script to generate.
type CompletionCmd struct {
	Shell string `arg:"" enum:"bash,zsh,fish"`
}

// MCPCmd starts the Model Context Protocol server over standard input/output.
type MCPCmd struct{}
