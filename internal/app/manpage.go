package app

// manPage is the canonical roff manual emitted by the man command.
const manPage = `.TH CHIBI 1 "" "chibi" "User Commands"
.SH NAME
chibi \- Git-style local AniList list manager and anime/manga tracker
.SH SYNOPSIS
.B chibi
.RI [ command ]
.br
.B chibi --version
.br
.B chibi list show
.RI [ options ]
.br
.B chibi list set
.I ID-OR-TITLE...
.RI [ options ]
.br
.B chibi update
.I ID-OR-TITLE...
.RI [ options ]
.br
.B chibi theme list
.br
.B chibi theme set
.I THEME COLOR
.SH DESCRIPTION
.B chibi
is a terminal client for AniList. It downloads anime and manga lists into a local SQLite database, stages edits locally, and sends those edits to AniList only when requested. Local list browsing, filtering, title matching, diff, and prune do not make API requests.
.PP
Running
.B chibi
without arguments displays the command help. Use
.B --help
after any command to see its flags and arguments.
.PP
Use
.B chibi --version
to print the version embedded in the binary. Exact release tags print as
.I vX.Y.Z
; builds from untagged commits append the short commit hash to the latest reachable version tag.
.SH LOCAL WORKFLOW
.IP "1." 4
Run
.BR "chibi auth login" .
A successful login automatically pushes staged changes and downloads both anime and manga lists. The default user is the authenticated AniList viewer; use
.B --user
to pull another public user's list with a later
.B chibi pull
command.
.IP "2." 4
Browse with
.BR "chibi ls" ,
or stage edits with
.B chibi update
or
.BR "chibi list set" .
Edits remain local.
.IP "3." 4
Review pending edits with
.B chibi diff
and inspect the pending count and last pull time with
.BR "chibi status" .
.IP "4." 4
Run
.B chibi push
to send staged edits, or
.B chibi sync
to push them and then download fresh lists.
.PP
.B chibi pull
refuses to replace a state that has staged edits. Push, sync, or discard the pending edits first. A failed push leaves staged edits available for retry. Sync does not start its pull if pushing fails.
.SH COMMANDS
.TP
.B auth login
Prints AniList's authorization URL, then prompts for the authorization code or the redirected URL. Chibi exchanges the code, saves the token encrypted in the local SQLite database, then pushes any staged edits and downloads fresh anime and manga lists.
.TP
.B auth logout
Removes the encrypted access token from the local SQLite database.
.TP
.B auth status
Reports whether an access token is configured; it does not validate the token against AniList.
.TP
.B media search
.I TERM
Searches AniList for anime by default. Use
.B --type MANGA
to search manga. Alias:
.BR "media find" .
The result limit defaults to 10 and must be between 1 and 50. Use
.B --json
to print the raw response as JSON.
.TP
.B media show
.I ID
Fetches and displays detailed anime information by default. Use
.B --type MANGA
for manga. Alias:
.BR "media info" .
Use
.B --json
to print the raw response as JSON.
.TP
.B list show
Displays filtered entries from the local cache. Aliases:
.BR "list view" ,
.BR "list ls" .
.TP
.B ls
Displays the cached anime list with status CURRENT by default. Aliases:
.BR watch ,
.BR watching .
.TP
.B list set
.I ID-OR-TITLE...
Stages changes for a cached entry, or creates a local entry when an unknown numeric ID is supplied with
.B --status.
Aliases:
.BR "list edit" ,
.BR "list stage" .
.TP
.B update
.I ID-OR-TITLE...
Shortcut for
.BR "list set" .
Alias:
.BR up .
.TP
.B pull
Downloads the authenticated user's anime and manga entries. Use
.B --user NAME
to specify a username. Alias:
.BR fetch .
Pending staged edits prevent pull from overwriting the local state.
.TP
.B status
Shows the state database path, number of pending changes, and time of the last pull.
.TP
.B diff
Shows staged values next to saved pre-edit values. Alias:
.BR changes .
Entries from older JSON state without saved originals are identified as having unavailable original values.
.TP
.B push
Sends each staged entry to AniList. Requires authentication. Requests are spaced to reduce the chance of hitting AniList's rate limit. If a request fails, the remaining changes stay staged for retry.
Alias:
.BR publish .
.TP
.B sync
Pushes staged changes and then downloads the authenticated user's lists. If push fails, pull is skipped.
Alias:
.BR refresh .
.TP
.B prune
Discards staged changes. When original values are available, the cached entries are restored. For older staged changes with no saved original, the pending edits are cleared and Chibi recommends pulling again to refresh the cache. Aliases:
.BR discard ,
.BR reset .
.TP
.B query
.I GRAPHQL-DOCUMENT
Sends an arbitrary GraphQL query to AniList. Alias:
.BR gql .
Use
.B --vars JSON
to pass variables as a JSON object. Use
.B --mutate
to mark the request as a mutation; the document must begin with the GraphQL
.B mutation
keyword. The command prints the returned data as indented JSON.
.TP
.B theme list
Displays all configured theme colors and the configuration path.
.TP
.B theme set
.I THEME COLOR
Sets the requested semantic theme color in the user's
.I config.toml
file. Theme keys are primary, success, warning, error, table_header, table_id, table_format, table_metric, table_repeating, key_text, value_text, or spinner; keys are case-insensitive and underscores or hyphens are accepted. If the file contains invalid TOML, Chibi reports the parse error without overwriting it.
.TP
.B man
Prints this manual in roff format. Use
.B --output PATH
to write it to a file.
.TP
.B completion
.I SHELL
Prints a shell completion script for
.BR bash ,
.BR zsh ,
or
.BR fish .
.TP
.B mcp
Starts Chibi's Model Context Protocol server over standard input and output for an MCP-compatible agent. The stream is reserved for protocol messages; the server does not print styled CLI output. It reuses the configured access token and SQLite database. It exposes cached list and change tools, local staging and prune operations, explicit pull/push/sync and GraphQL tools, JSON resources for state/lists/changes, and prompts for progress updates and reviewed syncing. Remote tools require authentication. AniList calls use the same paced client as the CLI.
.PP
MCP writes are direct tool operations. Clients should inspect changes before push or sync when user review is required. Pull refuses to overwrite staged changes; push clears them only after every mutation succeeds.
.SH GLOBAL OPTIONS
.TP
.B --json, --raw, -j
Print command results as structured JSON. The flag can appear before or after the command. It applies to data views and operation summaries, including list, media, status, diff, staging, pull, push, sync, auth, theme, manual, and completion commands. Interactive login keeps its prompts on standard error and emits its result to standard output as JSON. Help and version output remain plain text. The option cannot be used with
.B mcp
because standard output carries the MCP protocol.
.SH LIST DISPLAY OPTIONS
These options are accepted by
.B chibi ls
and
.BR "chibi list show" .
.TP
.B --type, -t, --kind TYPE
Media type:
.B ANIME
or
.BR MANGA .
The default is
.BR ANIME .
Enum values accept uppercase or lowercase.
.TP
.B --status, -s, --state STATUS
Filter by
.BR CURRENT ,
.BR PLANNING ,
.BR COMPLETED ,
.BR DROPPED ,
.BR PAUSED ,
or
.BR REPEATING .
The default is
.BR CURRENT .
.B ALL
disables status filtering.
.TP
.B --search, -q, --title TEXT
Fuzzy-matches titles locally and tolerates minor spelling differences. With the default sort, closer matches appear first.
.TP
.B --min-score, -m SCORE
Include entries with a score at least this value.
.TP
.B --max-score, -M SCORE
Include entries with a score no greater than this value. Score bounds must be from 0 to 100, and the minimum cannot exceed the maximum.
.TP
.B --min-progress, -p COUNT
Include entries whose episode or chapter progress is at least
.IR COUNT .
.TP
.B --max-progress, -P COUNT
Include entries whose episode or chapter progress is at most
.IR COUNT .
Progress bounds cannot be negative, and the minimum cannot exceed the maximum.
.TP
.B --sort, -o, --order ORDER
Sort by
.BR DEFAULT ,
.BR TITLE ,
.BR PROGRESS ,
.BR SCORE ,
or
.BR NEXT_EPISODE .
With a search term and DEFAULT order, results are ranked by title match.
.TP
.B --limit, -n, --count COUNT
Maximum number of results. Zero (the default) means no limit.
.SH MEDIA OPTIONS
These options are accepted by
.B chibi media search
and
.BR "chibi media show" .
.TP
.B --type, -t, --kind TYPE
Choose
.B ANIME
or
.BR MANGA .
The default is
.BR ANIME .
Values accept uppercase or lowercase.
.TP
.B --limit COUNT
Maximum search results for
.BR "media search" .
The default is 10; the range is 1 through 50. This flag is not used by
.BR "media show" .
.SH LIST UPDATE OPTIONS
These options are accepted by
.B chibi update,
.B chibi up
and
.BR "chibi list set" .
.TP
.B ID-OR-TITLE...
A positive AniList media ID or a title in the selected type's local cache. Titles can be typed as multiple unquoted words. Title lookup is fuzzy; ambiguous title matches require an ID. For title matching, the item must already be cached.
.TP
.B --status, -s, --state STATUS
Set the AniList list status. Existing entries keep their current status when this flag is omitted. A status is required when adding an unknown numeric ID.
.TP
.B --progress, -p COUNT
Set progress to this absolute episode or chapter count. It does not mean "add this many."
.TP
.B --increment, -i, --one
Add exactly one to the cached progress. This is useful after watching one episode or reading one chapter. The entry must be cached, this option cannot be combined with
.BR --progress ,
and progress cannot advance past a known total.
.TP
.B --score, -r SCORE, --rating SCORE
Set the score from 0 to 100.
.TP
.B --notes, -n TEXT, --note TEXT
Set notes. Pass an empty string to clear them.
.TP
.B --type, -t, --kind TYPE
Select
.B ANIME
or
.BR MANGA .
The default is
.BR ANIME .
Type values accept uppercase or lowercase.
.PP
At least one field must be supplied. Absolute progress must be nonnegative; scores must be from 0 to 100. Existing status, progress, score, and notes are retained when their corresponding options are omitted. The title or ID and selected media type determine which local entry is staged.
.SH API BEHAVIOR
GraphQL requests use AniList's public endpoint over HTTPS. The client spaces requests by at least 2.1 seconds and reports the server's Retry-After value when a rate-limit error occurs; if the server omits Retry-After, the message recommends waiting 60 seconds. Network commands include auth login, media search/show, query, pull, push, sync, and MCP operations that call AniList. Local list display, update staging, diff, status, prune, and theme commands do not make API requests. Pull and push require an access token; public media search/show and query can run without one.
.SH STORAGE
Configuration is stored in the operating system's user configuration directory under
.IR chibi .
On Linux this is usually
.IR ~/.config/chibi/ .
The SQLite database is
.IR state.db .
It contains the last downloaded anime and manga lists, staged changes, saved pre-edit values used by diff and prune, and an encrypted secrets table for the access token. The token uses AES-256-GCM. The database is created with private file permissions and indexed for media ID, title, and list status lookups.
.PP
If a legacy
.I state.json
file is found beside the database, Chibi imports it into SQLite on first use and leaves the JSON file untouched as a backup. Legacy staged changes may lack saved originals; prune clears those pending changes and recommends a new pull to refresh their cached values.
.SH CONFIGURATION AND THEMES
Theme settings are stored in the
.B [theme]
section of
.IR config.toml .
OAuth client credentials are supplied by the build and cannot be set in
.IR config.toml .
Release builds include the project's credentials as defaults; these are embedded
in the executable and can be extracted. Source builds use empty defaults and
require credentials in the ignored
.I internal/config/credentials.go
before building. The registered redirect URI must be
.BR https://anilist.co/api/v2/oauth/pin .
The access token is encrypted with AES-256-GCM in the SQLite secrets table. The key is embedded in release builds and can also be extracted, so encryption protects against casual database inspection but not an attacker with the matching binary. Keep the \fBCHIBI_TOKEN_ENCRYPTION_KEY\fR value stable across releases.
.PP
Theme colors are read from the
.B [theme]
section of the user's
.I config.toml
file. Recognized keys are
.BR primary ,
.BR success ,
.BR warning ,
.BR error ,
.BR table_header ,
.BR table_id ,
.BR table_format ,
.BR table_metric ,
.BR table_repeating ,
.BR key_text ,
.BR value_text ,
and
.BR spinner .
The project ships a sample
.I config.toml.example
with semantic color keys for status colors, table headers, IDs, metrics, detail labels and values, and spinners. Colors are TOML strings containing terminal color values such as hex values. Use
.B chibi theme set primary COLOR
to change the primary color from the command line.
.SH EXAMPLES
.nf
chibi                         # show help
chibi auth login              # authorize and sync your lists
chibi pull                    # download your lists again
chibi theme list              # show every theme color
chibi theme set success COLOR # change the success color
chibi ls                      # show currently watching anime
chibi ls --type manga --status all --sort score
chibi ls --search "blue box" --min-progress 3
chibi update -i The Daily     # add one episode to a cached title
chibi update 12345 --progress 8
chibi list set "Blue Box" --score 85 --notes "read next volume"
chibi diff                    # inspect staged field changes
chibi prune                   # discard staged changes
chibi push                    # send changes to AniList
chibi sync                    # push, then refresh local lists
chibi media search "Frieren" --type anime
chibi media show 154587 --type anime
chibi query 'query { Viewer { name } }'
chibi completion bash > chibi.bash
chibi mcp                     # serve tools, resources, and prompts over stdio
chibi man --output chibi.1
.fi
.SH EXIT STATUS
The command returns status 0 on success. Parsing, validation, local storage, authentication, network, GraphQL, and AniList errors are printed to standard error and return a nonzero status.
.SH SEE ALSO
.BR https://anilist.co/ ,
.BR https://github.com/CosmicPredator/chibi-cli
`
