# Quick start

Chibi keeps a local SQLite snapshot of your AniList lists. The short version is: install Chibi, sign in, pull once, then browse and stage changes locally.

## Install

Choose a release from [GitHub Releases](https://github.com/CosmicPredator/chibi-cli/releases), or build from source with Go 1.23 or later:

```sh
git clone https://github.com/CosmicPredator/chibi-cli.git
cd chibi-cli
go mod download
go build -buildvcs=false -o ./chibi ./cmd/chibi
```

Linux users can also install the published Snap with `sudo snap install chibi`. Windows users can try `winget install CosmicPredator.Chibi`.

## Configure AniList access

Create an AniList OAuth application and set its redirect URI to exactly:

```text
https://anilist.co/api/v2/oauth/pin
```

Chibi leaves the OAuth client ID and secret empty. Add the values from your AniList application to `config.toml` in Chibi's user configuration directory:

```toml
client_id = "YOUR_CLIENT_ID"
client_secret = "YOUR_CLIENT_SECRET"
```

Typical config directories are `~/.config/chibi` on Linux, `~/Library/Application Support/chibi` on macOS, and `%AppData%\chibi` on Windows. Chibi stores the config and SQLite database with private file permissions where the platform supports them.

Start login:

```sh
chibi auth login
```

Open the printed AniList URL, authorize the app, then paste the authorization code or the complete redirected URL into Chibi. The access token is saved locally; never paste it into an issue or share it in chat.

## Pull and browse

Download your anime and manga lists:

```sh
chibi pull
```

Then show currently watching anime (the default):

```sh
chibi ls
```

See [Browse your lists](/guide/lists) for filters and [Review and sync](/guide/sync) for how local changes reach AniList.

## Help and manual

Every command has contextual help:

```sh
chibi --help
chibi update --help
```

Print the detailed manual, or write a copy to a file:

```sh
chibi man
chibi man --output chibi.1
man ./chibi.1
```
