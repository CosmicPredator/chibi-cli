# Configuration and themes

Chibi stores its config and SQLite state under the operating system's user config directory in a `chibi` subdirectory. The config file is `config.toml`; the local list database is `state.db`.

Common locations:

| Platform | User config directory |
| --- | --- |
| Linux | `${XDG_CONFIG_HOME:-~/.config}/chibi` |
| macOS | `~/Library/Application Support/chibi` |
| Windows | `%AppData%\chibi` |

OAuth keys are described in [Authentication](/guide/authentication). Chibi creates its user config directory with private permissions and saves the credential file with mode `0600` where supported.

## Theme files

Chibi reads `theme.toml` from the current directory when one is present; otherwise it reads the theme from the user config directory. The repository's root `theme.toml` is a complete example. A small custom theme can override selected colors:

```toml
primary = "#B48EAD"
success = "#A3BE8C"
warning = "#EBCB8B"
error = "#BF616A"
table_header = "#B48EAD"
table_id = "#88C0D0"
table_format = "#A3BE8C"
table_metric = "#EBCB8B"
table_repeating = "#5E81AC"
key_text = "#B48EAD"
value_text = "#8FBCBB"
spinner = "#81A1C1"
```

Supported keys are `primary`, `success`, `warning`, `error`, `table_header`, `table_id`, `table_format`, `table_metric`, `table_repeating`, `key_text`, `value_text`, and `spinner`. Missing keys use built-in defaults.

```sh
chibi config
chibi config "#9B7AE8"
```

The optional color argument writes the primary color to `theme.toml` in the current directory. For full control, edit the TOML file directly.

## SQLite state

The `state.db` database stores the last pulled anime and manga lists, staged updates, and saved originals used by `diff` and `prune`. An older neighboring `state.json` is imported once if found and left untouched as a backup; new state is stored in SQLite.
