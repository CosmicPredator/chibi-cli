package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/CosmicPredator/chibi/internal/anilist"
	"github.com/CosmicPredator/chibi/internal/auth"
	"github.com/CosmicPredator/chibi/internal/config"
	"github.com/CosmicPredator/chibi/internal/output"
	"github.com/CosmicPredator/chibi/internal/state"
	"github.com/CosmicPredator/chibi/internal/version"
	"github.com/alecthomas/kong"
)

// Main parses process arguments, handles help, and runs the selected command.
func Main() {
	if len(os.Args) == 1 {
		os.Args = append(os.Args, "--help")
	}
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("chibi"),
		kong.Description("Chibi - Git but for your anime lists. A lightweight anime & manga tracker CLI app powered by AniList. Agent ready."),
		kong.Vars{"version": version.Version},
		kong.Help(helpPrinter()),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true, WrapUpperBound: 100}),
	)
	if err := Run(ctx, &cli); err != nil {
		if cli.JSON {
			if encodeErr := output.JSONWriter(os.Stderr, map[string]any{"error": err.Error()}); encodeErr != nil {
				fmt.Fprintln(os.Stderr, output.Error(encodeErr))
			}
		} else {
			fmt.Fprintln(os.Stderr, output.Error(err))
		}
		os.Exit(1)
	}
}

// Run dispatches a parsed CLI command to its application workflow.
func Run(ctx *kong.Context, cli *CLI) error {
	command := ctx.Command()
	for _, marker := range []string{" <", " ["} {
		if i := strings.Index(command, marker); i >= 0 {
			command = command[:i]
		}
	}
	paths, err := config.UserPaths()
	if err != nil {
		return err
	}
	// Migrate legacy list data before any secret access can create the new database.
	if _, err := state.Load(paths.StateFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Remove obsolete custom OAuth credentials stored by earlier builds.
	for _, name := range []string{"anilist_client_id", "anilist_client_secret"} {
		if err := state.DeleteSecret(paths.StateFile, name); err != nil {
			return err
		}
	}
	cfg, err := config.Load(paths.ConfigFile)
	if err != nil {
		return err
	}
	key, err := config.EncryptionKey(paths.Dir)
	if err != nil {
		return err
	}
	var token string
	migratedToken := false
	if command != "auth login" && command != "auth logout" {
		token, migratedToken, err = migrateSecret(paths.StateFile, "anilist_access_token", cfg.AccessToken, key, false)
		if err != nil {
			return err
		}
	}
	cfg.AccessToken = token
	if migratedToken || config.HasPlaintextSecrets(paths.ConfigFile) {
		if err := config.Save(paths.ConfigFile, cfg); err != nil {
			return fmt.Errorf("save config without plaintext secrets: %w", err)
		}
	}
	palette := output.Styles(cfg.Theme)
	palette.JSON = cli.JSON
	client := anilist.New(cfg.AccessToken)

	switch command {
	case "auth login":
		return login(paths.StateFile, key, palette)
	case "auth logout":
		if err := state.DeleteSecret(paths.StateFile, "anilist_access_token"); err != nil {
			return err
		}
		if palette.JSON {
			return output.JSONValue(map[string]any{"authenticated": false, "logged_out": true})
		}
		fmt.Println(palette.OK.Render("✓ Signed out"))
		return nil
	case "auth status":
		if palette.JSON {
			return output.JSONValue(map[string]any{"authenticated": cfg.AccessToken != ""})
		}
		if cfg.AccessToken == "" {
			fmt.Println(palette.Warn.Render("! Not authenticated"))
		} else {
			fmt.Println(palette.OK.Render("✓ Access token configured"))
		}
		return nil
	case "query":
		cmd := cli.Query
		if cmd.Mutate && !strings.HasPrefix(strings.TrimSpace(cmd.GraphQL), "mutation") {
			return errors.New("--mutate requires a GraphQL mutation operation")
		}
		variables := map[string]any{}
		if cmd.Vars != "" {
			if err := json.Unmarshal([]byte(cmd.Vars), &variables); err != nil {
				return fmt.Errorf("invalid variables JSON: %w", err)
			}
		}
		data, err := client.Query(cmd.GraphQL, variables)
		if err != nil {
			return err
		}
		return output.JSON(data, palette)
	case "media search":
		return mediaSearch(client, cli.Media.Search, palette)
	case "media show":
		return mediaShow(client, cli.Media.Show, palette)
	case "list show":
		return showList(paths.StateFile, cli.List.Show, palette)
	case "ls":
		return showList(paths.StateFile, cli.Ls, palette)
	case "list set":
		return stageListEdit(paths.StateFile, cli.List.Set, palette)
	case "update", "up":
		return stageListEdit(paths.StateFile, cli.Update, palette)
	case "pull":
		return pull(client, paths.StateFile, cli.Pull, palette)
	case "status":
		store, err := state.Load(paths.StateFile)
		if err != nil {
			return err
		}
		if palette.JSON {
			return output.JSONValue(map[string]any{
				"database": paths.StateFile, "user": store.User,
				"pending_changes": len(store.Pending), "last_pull": store.PulledAt.Format(time.RFC3339),
			})
		}
		fmt.Printf("%s %s\n%s %d\n%s %s\n", palette.Label.Render("Local state"), paths.StateFile, palette.Label.Render("Pending changes"), len(store.Pending), palette.Label.Render("Last pull"), store.PulledAt.Format(time.RFC3339))
		return nil
	case "diff", "changes":
		return showChanges(paths.StateFile, palette)
	case "push":
		return push(client, paths.StateFile, palette)
	case "sync":
		return syncLists(client, paths.StateFile, palette)
	case "prune", "discard", "reset":
		return prune(paths.StateFile, palette)
	case "theme list":
		if palette.JSON {
			return output.JSONValue(map[string]any{"theme": cfg.Theme, "config": paths.ConfigFile})
		}
		output.ThemeConfig(cfg.Theme, palette)
		fmt.Printf("Config: %s\n", paths.ConfigFile)
		return nil
	case "theme set":
		if err := setThemeColor(&cfg.Theme, cli.Theme.Set.Key, cli.Theme.Set.Color); err != nil {
			return err
		}
		if err := config.Save(paths.ConfigFile, cfg); err != nil {
			return fmt.Errorf("save theme color: %w", err)
		}
		updatedKey, _ := themeKey(cli.Theme.Set.Key)
		if palette.JSON {
			return output.JSONValue(map[string]any{"updated": updatedKey, "color": cli.Theme.Set.Color, "config": paths.ConfigFile})
		}
		fmt.Println(palette.OK.Render("✓ Updated theme color: " + updatedKey))
		fmt.Printf("Config: %s\n", paths.ConfigFile)
		return nil
	case "man":
		if palette.JSON {
			if cli.Man.Output != "" {
				if err := writeMan(cli.Man.Output); err != nil {
					return err
				}
				return output.JSONValue(map[string]string{"written": cli.Man.Output})
			}
			return output.JSONValue(map[string]string{"manual": manPage})
		}
		return writeMan(cli.Man.Output)
	case "completion":
		if palette.JSON {
			content, err := completionContent(cli.Completion.Shell)
			if err != nil {
				return err
			}
			return output.JSONValue(map[string]string{"shell": cli.Completion.Shell, "completion": content})
		}
		return completion(cli.Completion.Shell)
	case "mcp":
		if palette.JSON {
			return errors.New("--json cannot be used with mcp because stdout is reserved for MCP protocol messages")
		}
		return runMCP(paths.StateFile, cfg, client)
	default:
		return fmt.Errorf("unsupported command %q", command)
	}
}

// setThemeColor updates one semantic theme color from its TOML key name.
func setThemeColor(theme *config.Theme, key, value string) error {
	providedKey := key
	key, ok := themeKey(providedKey)
	if !ok {
		return fmt.Errorf("unknown theme key %q; run chibi theme list to list supported keys", providedKey)
	}
	if strings.TrimSpace(value) == "" {
		return errors.New("theme color cannot be empty")
	}
	switch key {
	case "primary":
		theme.Primary = value
	case "success":
		theme.Success = value
	case "warning":
		theme.Warning = value
	case "error":
		theme.Error = value
	case "table_header":
		theme.TableHeader = value
	case "table_id":
		theme.TableID = value
	case "table_format":
		theme.TableFormat = value
	case "table_metric":
		theme.TableMetric = value
	case "table_repeating":
		theme.TableRepeating = value
	case "key_text":
		theme.KeyText = value
	case "value_text":
		theme.ValueText = value
	case "spinner":
		theme.Spinner = value
	}
	return nil
}

// themeKey normalizes documented snake-case or kebab-case color keys.
func themeKey(value string) (string, bool) {
	key := strings.ReplaceAll(strings.ToLower(value), "-", "_")
	switch key {
	case "primary", "success", "warning", "error", "table_header", "table_id", "table_format", "table_metric", "table_repeating", "key_text", "value_text", "spinner":
		return key, true
	default:
		return "", false
	}
}

// migrateSecret promotes a legacy or embedded setting into encrypted SQLite storage.
func migrateSecret(databasePath, name, fallback string, key []byte, preferFallback bool) (string, bool, error) {
	stored, found, err := state.GetSecret(databasePath, name, key)
	if err != nil {
		if fallback == "" || !preferFallback {
			return "", false, err
		}
		if saveErr := state.SetSecret(databasePath, name, fallback, key); saveErr != nil {
			return "", false, fmt.Errorf("replace unreadable %s in encrypted local database: %w", name, saveErr)
		}
		return fallback, true, nil
	}
	if preferFallback && fallback != "" {
		if err := state.SetSecret(databasePath, name, fallback, key); err != nil {
			return "", false, fmt.Errorf("replace %s in encrypted local database: %w", name, err)
		}
		return fallback, true, nil
	}
	if found {
		return stored, false, nil
	}
	if fallback == "" {
		return "", false, nil
	}
	if err := state.SetSecret(databasePath, name, fallback, key); err != nil {
		return "", false, fmt.Errorf("store %s in encrypted local database: %w", name, err)
	}
	return fallback, true, nil
}

// login obtains an authorization code interactively and saves the returned token.
func login(databasePath string, key []byte, palette output.Palette) error {
	if config.DefaultClientID == "" {
		return errors.New("AniList client ID is empty; configure internal/config/credentials.go before building")
	}
	if config.DefaultClientSecret == "" {
		return errors.New("AniList client secret is empty; configure internal/config/credentials.go before building")
	}
	if palette.JSON {
		fmt.Fprintln(os.Stderr, "Open and authorize:", auth.AuthorizationURL(config.DefaultClientID, config.RedirectURL))
		fmt.Fprint(os.Stderr, "Paste the authorization code or redirected URL: ")
	} else {
		fmt.Println(palette.Label.Render("Open and authorize:"), auth.AuthorizationURL(config.DefaultClientID, config.RedirectURL))
		fmt.Print("Paste the authorization code or redirected URL: ")
	}
	var input string
	if _, err := fmt.Scanln(&input); err != nil {
		return err
	}
	code := auth.ParseCode(input)
	stop := output.StartSpinner("Exchanging AniList authorization code", palette.Spinner)
	token, err := auth.ExchangeCode(config.DefaultClientID, config.DefaultClientSecret, config.RedirectURL, code)
	stop()
	if err != nil {
		return err
	}
	if err := state.SetSecret(databasePath, "anilist_access_token", token, key); err != nil {
		return err
	}
	if palette.JSON {
		result, err := syncState(anilist.New(token), databasePath, palette)
		if err != nil {
			return err
		}
		return output.JSONValue(map[string]any{"authenticated": true, "token_saved": true, "sync": result})
	}
	fmt.Println(palette.OK.Render("✓ Access token encrypted and saved to local database"))
	fmt.Println(palette.Label.Render("Syncing AniList lists..."))
	return syncLists(anilist.New(token), databasePath, palette)
}
