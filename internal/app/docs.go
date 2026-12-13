package app

import (
	"fmt"
	"os"
)

// writeMan prints the source manual or writes it to the requested path.
func writeMan(path string) error {
	content := manPage
	if path == "" {
		_, err := fmt.Print(content)
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// completion prints the generated completion script for a supported shell.
func completion(shell string) error {
	content, err := completionContent(shell)
	if err != nil {
		return err
	}
	_, err = fmt.Print(content)
	return err
}

// completionContent returns the generated script for a supported shell.
func completionContent(shell string) (string, error) {
	switch shell {
	case "bash":
		return `_chibi(){
  local cur="${COMP_WORDS[COMP_CWORD]}" prev="${COMP_WORDS[COMP_CWORD-1]}"
	  local root='auth query gql media list ls watch watching pull fetch status diff changes update up push publish sync refresh prune discard reset theme man completion mcp --version --json --raw -j --help'
  local auth='login logout status' media='search find show info' list='show view ls set edit stage' shells='bash zsh fish'
  local filters='--type --kind -t --status --state -s --search --title -q --min-score -m --max-score -M --min-progress -p --max-progress -P --sort --order -o --limit --count -n'
  local theme_keys='primary success warning error table_header table-header table_id table-id table_format table-format table_metric table-metric table_repeating table-repeating key_text key-text value_text value-text spinner'
  if [[ $COMP_CWORD -eq 1 ]]; then COMPREPLY=( $(compgen -W "$root" -- "$cur") ); return; fi
  case "${COMP_WORDS[1]}" in
    auth) COMPREPLY=( $(compgen -W "$auth" -- "$cur") );;
    media) COMPREPLY=( $(compgen -W "$media" -- "$cur") );;
    list)
      if [[ ${COMP_WORDS[2]} == show || ${COMP_WORDS[2]} == view || ${COMP_WORDS[2]} == ls ]]; then COMPREPLY=( $(compgen -W "$filters" -- "$cur") );
      elif [[ ${COMP_WORDS[2]} == set || ${COMP_WORDS[2]} == edit || ${COMP_WORDS[2]} == stage ]]; then COMPREPLY=( $(compgen -W '--status --state -s --progress --episode -p --increment --one -i --score --rating -r --notes --note -n --type --kind -t' -- "$cur") );
      else COMPREPLY=( $(compgen -W "$list" -- "$cur") ); fi;;
    ls|watch|watching)
      case "$prev" in
        --type|--kind|-t) COMPREPLY=( $(compgen -W 'ANIME MANGA anime manga' -- "$cur") );;
        --status|--state|-s) COMPREPLY=( $(compgen -W 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING ALL current planning completed dropped paused repeating all' -- "$cur") );;
        --sort|--order|-o) COMPREPLY=( $(compgen -W 'DEFAULT TITLE PROGRESS SCORE NEXT_EPISODE default title progress score next_episode' -- "$cur") );;
        *) COMPREPLY=( $(compgen -W "$filters" -- "$cur") );;
      esac;;
    completion) COMPREPLY=( $(compgen -W "$shells" -- "$cur") );;
    theme)
      if [[ $COMP_CWORD -eq 2 ]]; then COMPREPLY=( $(compgen -W 'list set' -- "$cur") );
      elif [[ ${COMP_WORDS[2]} == set && $COMP_CWORD -eq 3 ]]; then COMPREPLY=( $(compgen -W "$theme_keys" -- "$cur") ); fi;;
  esac
}; complete -F _chibi chibi
`, nil
	case "zsh":
		return `#compdef chibi
_chibi() {
  local -a theme_keys
  theme_keys=(primary success warning error table_header table-header table_id table-id table_format table-format table_metric table-metric table_repeating table-repeating key_text key-text value_text value-text spinner)
  if [[ ${words[2]} == theme && ${words[3]} == set && $CURRENT -eq 4 ]]; then
    _describe 'theme key or primary color' theme_keys
    return
  fi
  _arguments '--version[Print version information and quit]' '--json[Print command results as JSON]' '--raw[Print command results as JSON]' '-j[Print command results as JSON]' '--help[Show help]' \\
    '1:command:((auth\\:Authentication query\\:GraphQL gql\\:GraphQL media\\:Media list\\:Local-list ls\\:List watch\\:Watch watching\\:Watching pull\\:Download fetch\\:Fetch status\\:Status diff\\:Changes changes\\:Changes update\\:Update up\\:Update push\\:Push publish\\:Publish sync\\:Sync refresh\\:Refresh prune\\:Prune discard\\:Discard reset\\:Reset theme\\:Theme man\\:Manual completion\\:Completions mcp\\:MCP-server))' \\
    '2:subcommand:((login logout status search show set list bash zsh fish))' \\
    '*:arguments:_files'
}
compdef _chibi chibi
`, nil
	case "fish":
		return `complete -c chibi -f -n '__fish_use_subcommand' -a 'auth query gql media list ls watch watching pull fetch status diff changes update up push publish sync refresh prune discard reset theme man completion mcp'
complete -c chibi -l version -d 'Print version information and quit'
complete -c chibi -l json -s j -d 'Print command results as JSON'
complete -c chibi -l raw -d 'Print command results as JSON'
complete -c chibi -f -n '__fish_seen_subcommand_from auth' -a 'login logout status'
complete -c chibi -f -n '__fish_seen_subcommand_from media' -a 'search find show info'
complete -c chibi -f -n '__fish_seen_subcommand_from list' -a 'show view ls set edit stage'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l status -l state -s s -x -a 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING current planning completed dropped paused repeating'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l type -l kind -s t -x -a 'ANIME MANGA anime manga'
complete -c chibi -f -n '__fish_seen_subcommand_from set edit stage' -l progress -l episode -s p -l increment -l one -s i -l score -l rating -s r -l notes -l note -s n
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l type -l kind -s t -x -a 'ANIME MANGA anime manga'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l status -l state -s s -x -a 'CURRENT PLANNING COMPLETED DROPPED PAUSED REPEATING ALL current planning completed dropped paused repeating all'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l sort -l order -s o -x -a 'DEFAULT TITLE PROGRESS SCORE NEXT_EPISODE default title progress score next_episode'
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l search -l title -s q
complete -c chibi -f -n '__fish_seen_subcommand_from ls watch watching' -l min-score -l max-score -l min-progress -l max-progress -l limit
complete -c chibi -f -n '__fish_seen_subcommand_from completion' -a 'bash zsh fish'
complete -c chibi -f -n '__fish_seen_subcommand_from theme' -a 'list set'
complete -c chibi -f -n '__fish_seen_subcommand_from theme; and __fish_seen_subcommand_from set; and test (count (commandline -opc)) -eq 3' -a 'primary success warning error table_header table-header table_id table-id table_format table-format table_metric table-metric table_repeating table-repeating key_text key-text value_text value-text spinner'
`, nil
	}
	return "", fmt.Errorf("unsupported completion shell %q", shell)
}
