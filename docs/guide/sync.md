# Review and sync

Chibi treats the downloaded lists as your local working copy. Updates are staged in SQLite and sent to AniList by `push` or `sync`. After `chibi auth login` succeeds, Chibi automatically runs the sync workflow.

## The usual loop

```sh
chibi pull
chibi ls
chibi update -i "Blue Box"
chibi diff
chibi push
```

- `pull` downloads anime and manga lists. It refuses to overwrite staged edits.
- `diff` shows staged values beside their saved original values.
- `push` sends staged entries to AniList. Requests are sequential and paced; if a request fails, staged entries remain so you can review or retry.
- `sync` pushes staged entries and then pulls a fresh snapshot. If push fails, the pull does not start.
- `prune` discards staged edits and restores saved original values where available.
- `status` shows the local database path, pending count, and last pull time.

```sh
chibi status
chibi changes
chibi discard
chibi refresh
```

`changes`, `discard`, and `refresh` are aliases for `diff`, `prune`, and `sync` respectively. `push` is also available as `publish`.

## If an original value is missing

Newer staged edits save their original values, allowing `prune` to restore the cache. Some older imported edits may not have originals. Chibi reports those entries as unrestored; after discarding them, run a fresh `pull` to refresh the cache. A pull is blocked while any staged entries remain.

## API pacing

All AniList GraphQL calls go through Chibi's shared client, which spaces successive requests by at least 2.1 seconds and reports AniList rate-limit errors. Avoid repeatedly retrying failed pushes without checking the staged changes and the returned error.
