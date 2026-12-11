#!/usr/bin/env bash
# Publish the source-built AUR package for the current validated branch commit.
set -euo pipefail

if [[ -z "${AUR_KEY:-}" ]]; then
  echo "AUR_KEY is required to publish chibi-cli-git" >&2
  exit 1
fi

repo_root=$(git rev-parse --show-toplevel)
latest_tag=$(git describe --tags --abbrev=0 --match='v[0-9]*' 2>/dev/null || true)
if [[ -n "${latest_tag}" ]]; then
  version_base=${latest_tag#v}
  commit_count=$(git rev-list "${latest_tag}..HEAD" --count)
else
  version_base=0.0.0
  commit_count=$(git rev-list HEAD --count)
fi
short_hash=$(git rev-parse --short=7 HEAD)
pkgver="${version_base}.r${commit_count}.g${short_hash}"

tmp_dir=$(mktemp -d)
trap 'rm -r -- "${tmp_dir}"' EXIT
key_path="${tmp_dir}/aur_key"
printf '%s\n' "${AUR_KEY}" > "${key_path}"
chmod 600 "${key_path}"
export GIT_SSH_COMMAND="ssh -i ${key_path} -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -F /dev/null"

aur_repo="${tmp_dir}/chibi-cli-git"
git clone --quiet ssh://aur@aur.archlinux.org/chibi-cli-git.git "${aur_repo}"
cp "${repo_root}/packaging/aur/chibi-cli-git/PKGBUILD" "${aur_repo}/PKGBUILD"
cp "${repo_root}/packaging/aur/chibi-cli-git/.SRCINFO" "${aur_repo}/.SRCINFO"
sed -i "s/^pkgver=.*/pkgver=${pkgver}/" "${aur_repo}/PKGBUILD"
sed -i "s/^\([[:space:]]*pkgver = \).*/\1${pkgver}/" "${aur_repo}/.SRCINFO"

git -C "${aur_repo}" config user.name 'Chibi release bot'
git -C "${aur_repo}" config user.email 'github-actions[bot]@users.noreply.github.com'
git -C "${aur_repo}" add PKGBUILD .SRCINFO
if git -C "${aur_repo}" diff --cached --quiet; then
  echo "chibi-cli-git is already current at ${pkgver}"
  exit 0
fi

git -C "${aur_repo}" commit --quiet -m "Update chibi-cli-git to ${pkgver}"
git -C "${aur_repo}" push --quiet origin HEAD
echo "Published chibi-cli-git ${pkgver}"
