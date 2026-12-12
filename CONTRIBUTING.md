# Contributing to Chibi

Thanks for considering a contribution. Bug reports, documentation fixes, and focused code changes are welcome.

## Before you start

- For bugs, include the command you ran, expected behavior, actual behavior, and relevant output. Remove access tokens, authorization codes, OAuth credentials, private notes, and other personal data before sharing logs.
- For larger changes, open an issue first so the scope and approach can be discussed before implementation.
- Keep pull requests focused. Explain the user-visible change and note any limitations or migration considerations.

## Development setup

Follow the [Build and develop guide](https://chibi-cli.pages.dev/guide/build) for prerequisites, build commands, tests, and documentation workflows. Review [AGENTS.md](AGENTS.md) for the project's detailed coding and architecture rules.

Before submitting a change, run the checks relevant to it. For Go changes, format the code and run `task check`; for documentation changes, run `task docs:build`. User-facing CLI changes should keep the command help, shell completions, generated man page, README, and documentation site aligned.

Tests must be deterministic and offline. Use temporary directories for database and configuration tests, and stub HTTP requests. Do not use or modify your personal Chibi config or state while testing.

## Pull requests

1. Create a branch from `main`.
2. Make the smallest coherent change and add or update tests and documentation where needed.
3. Run the relevant checks and describe their results in the pull request.
4. Link related issues and include example output or screenshots for visible UI changes.

Use a concise imperative commit subject prefixed with a fitting Gitmoji, for example `✨ Add fuzzy title matching`. Keep commits focused; do not include generated binaries, local databases, tokens, or credentials.

## AI assistance disclosure

AI was used to generate the project's mascot image and assist with some parts of the code. The code has been manually reviewed. Contributions that use AI assistance should still be checked by the author for correctness, security, licensing, and alignment with the project conventions; the contributor remains responsible for the submitted changes.
