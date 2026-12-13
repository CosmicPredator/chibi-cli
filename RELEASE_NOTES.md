## Overview

Chibi v2.0.1 is a maintenance release that improves machine-readable CLI output, AniList list syncing, and Arch Linux packaging.

## Added

- Use global `--json` or `-j` flags to emit structured results across CLI commands; `--raw` remains an alias.
- Install the Chibi man page with the prebuilt `chibi-cli-bin` AUR package.
- Include the GNU GPL v3 license text in the repository and release metadata.

## Fixed

- Deduplicate media returned across AniList status and custom list groups before saving the local snapshot, avoiding SQLite uniqueness errors during pulls and syncs.

See the [Chibi documentation](https://chibi-cli.pages.dev/) for installation, authentication, commands, and sync workflows.
