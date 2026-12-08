package app

// The command structs are kept separate from command behavior so Kong's CLI
// shape stays easy to scan as AniList features are added.
type MediaType string

const (
	MediaAnime MediaType = "ANIME"
	MediaManga MediaType = "MANGA"
)

type ListStatus string

type ListSort string

const (
	StatusCurrent   ListStatus = "CURRENT"
	StatusPlanning  ListStatus = "PLANNING"
	StatusCompleted ListStatus = "COMPLETED"
	StatusDropped   ListStatus = "DROPPED"
	StatusPaused    ListStatus = "PAUSED"
	StatusRepeating ListStatus = "REPEATING"
	StatusAll       ListStatus = "ALL"
)

type CLI struct {
	Auth       AuthCmd       `cmd:"" help:"Sign in to AniList and manage your session"`
	Query      QueryCmd      `cmd:"" aliases:"gql" help:"Run a custom AniList GraphQL query or mutation"`
	Media      MediaCmd      `cmd:"" help:"Search for anime and manga or inspect a title"`
	List       ListCmd       `cmd:"" help:"View cached entries and stage list changes"`
	Update     ListSetCmd    `cmd:"" aliases:"up" help:"Stage a list update by ID or cached title"`
	Ls         ListShowCmd   `cmd:"" aliases:"watch,watching" help:"Show cached list entries (defaults to currently watching anime)"`
	Pull       PullCmd       `cmd:"" aliases:"fetch" help:"Download your AniList entries into local state"`
	Status     StatusCmd     `cmd:"" help:"Show local state and pending changes"`
	Diff       DiffCmd       `cmd:"" aliases:"changes" help:"View staged local changes"`
	Push       PushCmd       `cmd:"" aliases:"publish" help:"Apply staged changes to AniList"`
	Sync       SyncCmd       `cmd:"" aliases:"refresh" help:"Push staged changes, then download fresh state"`
	Prune      PruneCmd      `cmd:"" aliases:"discard,reset" help:"Discard staged local changes and restore the saved entries"`
	Config     ConfigCmd     `cmd:"" help:"View or configure terminal theme colors"`
	Man        ManCmd        `cmd:"" help:"Print or write the chibi manual"`
	Completion CompletionCmd `cmd:"" help:"Generate shell completion scripts"`
}

type AuthCmd struct {
	Login  AuthLoginCmd  `cmd:"" help:"Authorize chibi with AniList"`
	Logout AuthLogoutCmd `cmd:"" help:"Clear the saved AniList token"`
	Status AuthStatusCmd `cmd:"" help:"Check whether an AniList token is configured"`
}
type AuthLoginCmd struct{}
type AuthLogoutCmd struct{}
type AuthStatusCmd struct{}
type QueryCmd struct {
	GraphQL string `arg:""`
	Vars    string `help:"JSON object of GraphQL variables"`
	Mutate  bool   `help:"This operation is a mutation"`
}
type MediaCmd struct {
	Search MediaSearchCmd `cmd:"" aliases:"find" help:"Search AniList for anime or manga"`
	Show   MediaShowCmd   `cmd:"" aliases:"info" help:"Show detailed information for a media ID"`
}
type MediaSearchCmd struct {
	Term  string    `arg:""`
	Type  MediaType `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
	Limit int       `default:"10"`
	JSON  bool      `short:"j" aliases:"raw" help:"Print raw JSON instead of the styled result list"`
}
type MediaShowCmd struct {
	ID   int       `arg:""`
	Type MediaType `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
	JSON bool      `short:"j" aliases:"raw" help:"Print raw JSON instead of the styled detail view"`
}
type ListCmd struct {
	Set  ListSetCmd  `cmd:"" aliases:"edit,stage" help:"Stage changes to a cached entry"`
	Show ListShowCmd `cmd:"" aliases:"ls,view" help:"Show cached entries with filters"`
}
type ListSetCmd struct {
	Target    []string    `arg:"" name:"ID-OR-TITLE" help:"AniList media ID or title in your cached list (multiple words accepted)"`
	Status    *ListStatus `enum:"CURRENT,PLANNING,COMPLETED,DROPPED,PAUSED,REPEATING,current,planning,completed,dropped,paused,repeating" short:"s" aliases:"state" help:"Set list status (leave unset to keep the current status)"`
	Progress  *int        `short:"p" aliases:"episode" help:"Set episode or chapter progress to this absolute value"`
	Increment bool        `short:"i" aliases:"one" help:"Increase cached episode or chapter progress by one"`
	Score     *float64    `short:"r" aliases:"rating"`
	Notes     *string     `short:"n" aliases:"note"`
	Type      MediaType   `default:"ANIME" enum:"ANIME,MANGA,anime,manga" short:"t" aliases:"kind"`
}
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

type PullCmd struct {
	User string `help:"AniList username (defaults to authenticated account)"`
}
type StatusCmd struct{}
type DiffCmd struct{}
type PushCmd struct{}
type SyncCmd struct{}
type PruneCmd struct{}
type ConfigCmd struct {
	Theme string `arg:"" optional:""`
}
type ManCmd struct {
	Output string `help:"Write the man page to this path"`
}
type CompletionCmd struct {
	Shell string `arg:"" enum:"bash,zsh,fish"`
}
