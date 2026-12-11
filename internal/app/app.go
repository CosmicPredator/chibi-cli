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
		fmt.Fprintln(os.Stderr, output.Error(err))
		os.Exit(1)
	}
}

// Run dispatches a parsed CLI command to its application workflow.
func Run(ctx *kong.Context, cli *CLI) error {
	paths, err := config.UserPaths()
	if err != nil {
		return err
	}
	cfg := config.Load(paths.ConfigFile)
	config.LoadTheme(&cfg, paths.ThemeFile)
	palette := output.Styles(cfg.Theme)
	client := anilist.New(cfg.AccessToken)

	command := ctx.Command()
	for _, marker := range []string{" <", " ["} {
		if i := strings.Index(command, marker); i >= 0 {
			command = command[:i]
		}
	}
	switch command {
	case "auth login":
		return login(cfg, paths.ConfigFile, palette)
	case "auth logout":
		cfg.AccessToken = ""
		if err := config.Save(paths.ConfigFile, cfg); err != nil {
			return err
		}
		fmt.Println(palette.OK.Render("✓ Signed out"))
		return nil
	case "auth status":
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
		fmt.Printf("%s %s\n%s %d\n%s %s\n", palette.Label.Render("Local state"), paths.StateFile, palette.Label.Render("Pending changes"), len(store.Pending), palette.Label.Render("Last pull"), store.PulledAt.Format(time.RFC3339))
		return nil
	case "diff", "changes":
		return showChanges(paths.StateFile, palette)
	case "push":
		return push(client, paths.StateFile, palette)
	case "sync":
		if err := push(client, paths.StateFile, palette); err != nil {
			return err
		}
		return pull(client, paths.StateFile, PullCmd{}, palette)
	case "prune", "discard", "reset":
		return prune(paths.StateFile, palette)
	case "config":
		if cli.Config.Theme != "" {
			cfg.Theme.Primary = cli.Config.Theme
			if err := config.SaveTheme("theme.toml", cfg.Theme); err != nil {
				return err
			}
		}
		fmt.Printf("Theme primary: %s\nConfig: %s\nTheme file: %s\n", cfg.Theme.Primary, paths.ConfigFile, "theme.toml")
		return nil
	case "man":
		return writeMan(cli.Man.Output)
	case "completion":
		return completion(cli.Completion.Shell)
	case "mcp":
		return runMCP(paths.StateFile, cfg, client)
	default:
		return fmt.Errorf("unsupported command %q", command)
	}
}

// login obtains an authorization code interactively and saves the returned token.
func login(cfg config.Config, path string, palette output.Palette) error {
	if cfg.ClientID == "" {
		return errors.New("set client_id in config.toml or internal/config/config.go")
	}
	if cfg.ClientSecret == "" {
		return errors.New("set client_secret in config.toml or internal/config/config.go before using the authorization-code flow")
	}
	fmt.Println(palette.Label.Render("Open and authorize:"), auth.AuthorizationURL(cfg.ClientID, config.RedirectURL))
	fmt.Print("Paste the authorization code or redirected URL: ")
	var input string
	if _, err := fmt.Scanln(&input); err != nil {
		return err
	}
	code := auth.ParseCode(input)
	stop := output.StartSpinner("Exchanging AniList authorization code", palette.Spinner)
	token, err := auth.ExchangeCode(cfg.ClientID, cfg.ClientSecret, config.RedirectURL, code)
	stop()
	if err != nil {
		return err
	}
	cfg.AccessToken = token
	if err := config.Save(path, cfg); err != nil {
		return err
	}
	fmt.Println(palette.OK.Render("✓ Access token saved to your user config"))
	return nil
}
