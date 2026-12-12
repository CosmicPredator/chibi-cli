# Quick start

Chibi keeps a local SQLite snapshot of your AniList lists. Install Chibi and sign in; login automatically syncs your lists so you can start browsing and staging changes locally.

## Install

Choose a release from [GitHub Releases](https://github.com/CosmicPredator/chibi-cli/releases). For source builds and development setup, see [Build from source](/guide/build).

Linux users can also install the published Snap with `sudo snap install chibi`. Windows users can try `winget install CosmicPredator.Chibi`.

## Configure AniList access

Create an AniList OAuth application and set its redirect URI to exactly:

```text
https://anilist.co/api/v2/oauth/pin
```

Release binaries include Chibi's OAuth client ID and client secret. These are compiled into the executable and can be extracted, so treat the client secret as public. Source builds use empty defaults and require credentials to be configured in the build. Typical config directories are `~/.config/chibi` on Linux, `~/Library/Application Support/chibi` on macOS, and `%AppData%\chibi` on Windows. Chibi stores the config and SQLite database with private file permissions where the platform supports them.

Start login:

```sh
chibi auth login
```

Open the printed AniList URL, authorize the app, then paste the authorization code or the complete redirected URL into Chibi. Chibi stores the access token encrypted locally and automatically syncs your lists; never paste the token into an issue or share it in chat.

## Browse

After login has synced your anime and manga lists, show currently watching anime (the default):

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
