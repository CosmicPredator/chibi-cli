# Configuration and local storage

Chibi keeps its `config.toml` and SQLite database (`state.db`) under the operating system's user config directory in a `chibi` subdirectory.

| Platform | Config directory |
| --- | --- |
| Linux | `${XDG_CONFIG_HOME:-~/.config}/chibi` |
| macOS | `~/Library/Application Support/chibi` |
| Windows | `%AppData%\chibi` |

The config directory is private, and Chibi creates config and database files with restrictive permissions where supported.

## Theme settings

Theme colors belong in the `[theme]` section of `config.toml`; there is no separate theme file. Use [config.toml.example](https://github.com/CosmicPredator/chibi-cli/blob/main/config.toml.example) as a complete example. A minimal customization looks like this:

```toml
[theme]
primary = "#B48EAD"
success = "#A3BE8C"
warning = "#EBCB8B"
error = "#BF616A"
```

Supported keys are `primary`, `success`, `warning`, `error`, `table_header`, `table_id`, `table_format`, `table_metric`, `table_repeating`, `key_text`, `value_text`, and `spinner`. Unset keys use built-in defaults.

```sh
chibi theme list
chibi theme set primary "#9B7AE8"
chibi theme set success "#A3BE8C"
chibi theme set table-header "#B48EAD"
```

`chibi theme list` displays every configured color and its sample. Use `chibi theme set THEME COLOR` to update any key: `primary`, `success`, `warning`, `error`, `table_header`, `table_id`, `table_format`, `table_metric`, `table_repeating`, `key_text`, `value_text`, or `spinner`. Keys are case-insensitive and accept either underscores or hyphens. Updates are saved to the `[theme]` section of the user's `config.toml`.
If the file contains invalid TOML, Chibi reports the parse error and leaves the file unchanged; fix the TOML before changing the theme.

## Credentials and encryption

OAuth client credentials come from the application build and cannot be configured in `config.toml`. The access token is stored in the encrypted `secrets` table in `state.db`. Existing plaintext tokens in older config files are migrated at startup and removed from TOML.

Release builds embed the AES key, so someone who can inspect the binary can recover it. Encryption protects the database contents at rest from casual inspection; it does not protect against an attacker who has both the database and the matching Chibi binary. Keep your database and executable private. CI and release builds use `CHIBI_TOKEN_ENCRYPTION_KEY`, supplied as 32 raw bytes or 64 hexadecimal characters; keep it stable across releases, or existing encrypted values will no longer decrypt. Source builds without an embedded key create a random `token.key` in the private config directory and reuse it across runs; back it up with `state.db`.

See [Authentication](/guide/authentication) for OAuth setup.

## SQLite state

The single `state.db` contains list data and staged changes in its list tables, metadata, and the encrypted `secrets` table. A neighboring legacy `state.json` is imported once and left untouched as a backup; Chibi does not write new state to JSON.
