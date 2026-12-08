package app

import (
	"fmt"
	"os"
)

func writeMan(path string) error {
	content := `CHIBI(1) User Commands

NAME
    chibi - local-first AniList GraphQL client

SYNOPSIS
    chibi <command>

DESCRIPTION
    Download AniList state with pull, stage edits locally with list set, then
    publish with push. sync pushes staged edits and downloads fresh state.
    query accepts any AniList GraphQL operation and JSON variables.

COMMANDS
    auth login|logout|status    Manage OAuth token
    media search|show           Search and inspect anime or manga
    ls (watch, watching)        Show currently watching anime (with filters)
    list show|view|ls           Inspect the cached list
    list set|edit|stage         Stage a list entry update
    pull                        Download anime and manga lists
    status                      Show local state and staged changes
    diff (changes)              View staged field-by-field changes
    push                        Apply staged list changes remotely
    sync                        Push changes, then refresh local state
    prune (discard, reset)      Discard staged changes and restore saved values
    query (gql)                 Run an arbitrary GraphQL query or mutation
    config                      Inspect or set theme primary color
    completion <bash|zsh|fish>  Generate shell completion

LIST FLAGS
    --type/-t/--kind            ANIME or MANGA (default ANIME)
    --status/-s/--state         List status (default CURRENT); ALL disables filtering
    --search/-q/--title         Case-insensitive title substring
    --min-score, --max-score    Score range
    --min-progress, --max-progress  Progress range
    --sort/-o/--order           DEFAULT, TITLE, PROGRESS, SCORE, NEXT_EPISODE
    --limit/-n/--count          Maximum result count
    list set ID-OR-TITLE        Stage changes by AniList ID or cached title
    man                         Print this manual

AUTH
    Configure client_id and client_secret and set the OAuth redirect URL to
    https://anilist.co/api/v2/oauth/pin. auth login prints an authorization
    URL; paste the authorization code or redirected URL when prompted.

FILES
    ~/.config/chibi/config.toml  OAuth settings
    ~/.config/chibi/state.json   Downloaded state and staged changes
    theme.toml                   Optional theme color overrides
`
	if path == "" {
		_, err := fmt.Print(content)
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

func completion(shell string) error {
	switch shell {
	case "bash":
		fmt.Print(`_chibi(){
  local cur="${COMP_WORDS[COMP_CWORD]}" prev="${COMP_WORDS[COMP_CWORD-1]}"
  local root='auth query gql media list ls watch watching pull fetch status diff changes push publish sync refresh prune discard reset config man completion'
  local auth='login logout status' media='search find show info' list='show view ls set edit stage' shells='bash zsh fish'
  local filters='--type --kind -t --status --state -s --search --title -q --min-score -m --max-score -M --min-progress -p --max-progress -P --sort --order -o --limit --count -n'
  if [[ $COMP_CWORD -eq 1 ]]; then COMPREPLY=( $(compgen -W "$root" -- "$cur") ); return; fi
  case "${COMP_WORDS[1]}" in
    auth) COMPREPLY=( $(compgen -W "$auth" -- "$cur") );;
    media) COMPREPLY=( $(compgen -W "$media" -- "$cur") );;
    list)
      if [[ ${COMP_WORDS[2]} == show || ${COMP_WORDS[2]} == view || ${COMP_WORDS[2]} == ls ]]; then COMPREPLY=( $(compgen -W "$filters" -- "$cur") );
      elif [[ ${COMP_WORDS[2]} == set || ${COMP_WORDS[2]} == edit || ${COMP_WORDS[2]} == stage ]]; then COMPREPLY=( $(compgen -W '--status --state -s --progress --episode -p --score --rating -r --notes --note -n --type --kind -t' -- "$cur") );
      else COMPREPLY=( $(compgen -W "$list" -- "$cur") ); fi;;
    ls|watch|watching)
      case "$prev" in
        --type|--kind|-t) COMPREPLY=( $(compgen -W 'ANIME MANGA anime manga' -- "$cur") );;
        --status|--state|-s) COMPREPLY=( $(compgen -W 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING ALL current planning completed dropped paused repeating all' -- "$cur") );;
        --sort|--order|-o) COMPREPLY=( $(compgen -W 'DEFAULT TITLE PROGRESS SCORE NEXT_EPISODE default title progress score next_episode' -- "$cur") );;
        *) COMPREPLY=( $(compgen -W "$filters" -- "$cur") );;
      esac;;
    completion) COMPREPLY=( $(compgen -W "$shells" -- "$cur") );;
  esac
}; complete -F _chibi chibi
`)
	case "zsh":
		fmt.Print(`#compdef chibi
_arguments '1:command:((auth\\:Authentication query\\:GraphQL gql\\:GraphQL media\\:Media list\\:Local-list ls\\:List watch\\:Watch watching\\:Watching pull\\:Download fetch\\:Fetch status\\:Status diff\\:Changes changes\\:Changes push\\:Push publish\\:Publish sync\\:Sync refresh\\:Refresh prune\\:Prune discard\\:Discard reset\\:Reset config\\:Theme man\\:Manual completion\\:Completions))' \\
  '2:subcommand:((login logout status search show set bash zsh fish))' \\
  '*:arguments:_files'
`)
	case "fish":
		fmt.Print(`complete -c chibi -f -n '__fish_use_subcommand' -a 'auth query gql media list ls watch watching pull fetch status diff changes push publish sync refresh prune discard reset config man completion'
complete -c chibi -f -n '__fish_seen_subcommand_from auth' -a 'login logout status'
complete -c chibi -f -n '__fish_seen_subcommand_from media' -a 'search find show info'
complete -c chibi -f -n '__fish_seen_subcommand_from list' -a 'show view ls set edit stage'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l status -l state -s s -x -a 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING current planning completed dropped paused repeating'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l type -l kind -s t -x -a 'ANIME MANGA anime manga'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l progress -l episode -s p -l score -l rating -s r -l notes -l note -s n
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l type -l kind -s t -x -a 'ANIME MANGA anime manga'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l status -l state -s s -x -a 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING ALL current planning completed dropped paused repeating all'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l sort -l order -s o -x -a 'DEFAULT TITLE PROGRESS SCORE NEXT_EPISODE default title progress score next_episode'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l search -l title -s q
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l min-score -l max-score -l min-progress -l max-progress -l limit
complete -c chibi -f -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'
`)
	}
	return nil
}
