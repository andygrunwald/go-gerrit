#!/usr/bin/env bash
#
# Replaces the imported test data with the current state of a public Gerrit project.
# See integration/data/README.md for details.

set -euo pipefail

SOURCE=https://gerrit.googlesource.com/plugins/webhooks
TARGET="$(cd "$(dirname "$0")" && pwd)/data/webhooks.bundle"

REPO=$(mktemp -d)
trap 'rm -rf "$REPO"' EXIT

echo "Downloading $SOURCE with all reviews ..."
git init --quiet --bare "$REPO"
git -C "$REPO" fetch --quiet "$SOURCE" '+refs/*:refs/*'
git -C "$REPO" symbolic-ref HEAD refs/heads/master
git -C "$REPO" repack -adq --depth=50 --window=250
git -C "$REPO" bundle create --quiet "$TARGET" --all

echo "Wrote $TARGET"
echo "Changes: $(git -C "$REPO" for-each-ref --format='%(refname)' 'refs/changes/*/*/meta' | wc -l | tr -d ' ')"
