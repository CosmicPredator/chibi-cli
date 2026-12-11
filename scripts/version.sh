#!/bin/sh

# Print the current release tag, or the latest reachable tag plus this commit's
# short hash when the working tree is not exactly at a version tag.
set -eu

commit=$(git rev-parse --short=7 HEAD)
tag=$(git describe --tags --match 'v[0-9]*' --abbrev=0 2>/dev/null ||
	git describe --tags --match '[0-9]*' --abbrev=0 2>/dev/null || true)
exact_tag=$(git describe --tags --match 'v[0-9]*' --exact-match HEAD 2>/dev/null ||
	git describe --tags --match '[0-9]*' --exact-match HEAD 2>/dev/null || true)

case "$tag" in
	v*) ;;
	'') ;;
	*) tag="v$tag" ;;
esac
case "$exact_tag" in
	v*) ;;
	'') ;;
	*) exact_tag="v$exact_tag" ;;
esac

if [ -z "$tag" ]; then
	printf 'v0.0.0-%s\n' "$commit"
elif [ "$exact_tag" = "$tag" ]; then
	printf '%s\n' "$tag"
else
	printf '%s-%s\n' "$tag" "$commit"
fi
