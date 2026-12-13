<div align="center">
  <img src="https://files.catbox.moe/kmvidk.png" width="100" alt="Chibi mascot" />

  <h1>Chibi for AniList</h1>
  <p><strong>Chibi - Git but for your anime lists.</strong><br />A lightweight anime &amp; manga tracker CLI app powered by AniList. Agent ready.</p>
  <p>
    <a href="https://github.com/CosmicPredator/chibi-cli/releases">Download Chibi</a>
    ·
    <a href="https://chibi-cli.pages.dev/">Read the documentation</a>
  </p>
</div>

Chibi is a local-first CLI for AniList. Keep an SQLite snapshot of your anime and manga lists, stage changes offline, and push them when you are ready. It also provides tools, resources, and prompts to MCP-compatible agents.

## Install

Download a release for Linux, macOS, or Windows from [GitHub Releases](https://github.com/CosmicPredator/chibi-cli/releases). Arch Linux users can install `chibi-cli-bin` or `chibi-cli-git` from the AUR.

## Get started

```sh
chibi auth login
chibi ls
chibi --json ls --status all
```

Login automatically syncs your AniList lists. The list command shows currently watching anime by default. Stage edits locally with `chibi update`, review them with `chibi diff`, then send them with `chibi push` or `chibi sync`.

## Documentation

Full documentation: **[https://chibi-cli.pages.dev/](https://chibi-cli.pages.dev/)**. It includes [installation and build instructions](https://chibi-cli.pages.dev/guide/build), command references, configuration, sync workflows, and MCP integration.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines and the [build and development guide](https://chibi-cli.pages.dev/guide/build) to set up a development environment.
