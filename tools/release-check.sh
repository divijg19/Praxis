#!/usr/bin/env bash
# Refuse to publish a tag that is not the reviewed merge commit on main.
set -euo pipefail

tag=${1:?release tag required}
base=${2:-origin/main}
die() {
    echo "Release check: $*" >&2
    exit 1
}

[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "Expected a stable vX.Y.Z tag"
cd "$(git rev-parse --show-toplevel)"
git rev-parse --verify HEAD >/dev/null 2>&1 || die "HEAD is not a commit"
git show-ref --verify --quiet "refs/tags/$tag" || die "Tag $tag is not checked out"
[[ $(git rev-parse "refs/tags/$tag^{commit}") == $(git rev-parse HEAD) ]] ||
    die "Checked-out commit does not match $tag"
git rev-parse --verify "$base^{commit}" >/dev/null 2>&1 || die "Missing $base"
git merge-base --is-ancestor HEAD "$base" || die "Release commit is not merged into $base"

mapfile -t parents < <(git rev-list --parents -n1 HEAD | tr ' ' '\n' | tail -n +2)
[[ ${#parents[@]} -eq 2 ]] || die "Release commit must be a two-parent merge commit"
[[ $(git rev-parse 'HEAD^{tree}') == $(git rev-parse 'HEAD^2^{tree}') ]] ||
    die "Merge tree differs from the reviewed second parent"

printf 'Release %s is merge commit %s with the reviewed tree.\n' "$tag" "$(git rev-parse HEAD)"
