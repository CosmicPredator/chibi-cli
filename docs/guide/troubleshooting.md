# Troubleshooting

## `chibi ls` says there is no local state

Authenticate, then download your lists:

```sh
chibi auth login
chibi pull
```

`ls`, list filters, title matching, `diff`, and `prune` work from the local snapshot. They do not fetch missing data automatically.

## Title matching is ambiguous or cannot find a title

Title matching only searches the selected media type in the local cache. Pull the list first. If more than one cached title is a close match, use its numeric AniList ID from `chibi ls --status all`.

## `pull` refuses because changes are staged

Review them before deciding what to do:

```sh
chibi diff
```

Use `chibi push` to send them, or `chibi prune` to discard them and restore saved local originals. Pull will not silently overwrite pending work.

## AniList rate-limit response

Chibi paces GraphQL requests by at least 2.1 seconds and surfaces AniList's retry delay when present. Wait for the reported interval before retrying. A push can partially apply before an API error; inspect the staged changes and your AniList list before deciding whether to retry.

## `unsupported_grant_type` during login

Check that the OAuth client ID and secret are correct and belong to the same app, and that the app's redirect URI is exactly `https://anilist.co/api/v2/oauth/pin`. Start a fresh login and paste the new code or complete redirect URL. See [Authentication](/guide/authentication).

## The theme appears unchanged

Chibi loads a `theme.toml` in the current working directory before the user config theme. Check which directory you launch Chibi from, and inspect the active primary theme path with:

```sh
chibi config
```

## Get help

Use built-in command help and the full manual:

```sh
chibi --help
chibi list show --help
chibi man
```

For a bug report, include the command and error text, but remove authorization codes, access tokens, client secrets, and private list notes first. Open an issue at [github.com/CosmicPredator/chibi-cli](https://github.com/CosmicPredator/chibi-cli/issues).
