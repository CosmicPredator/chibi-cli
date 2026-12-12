## Overview

Chibi v2 is a major rewrite of the AniList anime and manga tracker CLI. It brings a local-first workflow, encrypted SQLite storage, and agent-ready MCP support.

## Added

- Cache anime and manga lists locally, stage edits offline, review them with `chibi diff`, and sync when ready.
- Update entries by AniList ID or fuzzy-matched title, including multi-word titles and one-episode or one-chapter increments.
- Filter and sort cached lists by media type, status, title, score, and progress.
- Manage terminal colors with `chibi theme list` and `chibi theme set`.
- Connect MCP-compatible agents through Chibi's tools, resources, and prompts.
- Sync lists automatically after AniList login.

## Fixed

- Report configuration file read and TOML parsing errors instead of silently ignoring them.
- Allow `chibi sync` to pull the initial list snapshot when no local database exists yet.
- Keep AniList access tokens encrypted in the local SQLite database.

See the [Chibi documentation](https://chibi-cli.pages.dev/) for installation, authentication, commands, and sync workflows.
