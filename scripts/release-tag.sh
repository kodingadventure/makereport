#!/usr/bin/env bash
set -euo pipefail

git fetch --tags --quiet

latest_tag=$(git tag -l 'v[0-9]*.[0-9]*.[0-9]*' | sort -V | tail -1)

if [ -z "$latest_tag" ]; then
  echo "No existing version tags found. Starting from v0.0.0."
  major=0
  minor=0
  patch=0
else
  echo "Latest tag: $latest_tag"
  version="${latest_tag#v}"
  IFS='.' read -r major minor patch <<< "$version"
fi

if [ -n "$(git status --porcelain)" ]; then
  echo "Warning: working tree has uncommitted changes. The tag will point to HEAD ($(git rev-parse --short HEAD)) regardless."
fi

echo ""
echo "Select version bump:"
echo "  1) major ($major.$minor.$patch -> $((major + 1)).0.0)"
echo "  2) minor ($major.$minor.$patch -> $major.$((minor + 1)).0)"
echo "  3) patch ($major.$minor.$patch -> $major.$minor.$((patch + 1)))"
echo "  4) cancel"
read -r -p "Choice [1-4]: " choice

case "$choice" in
  1)
    new_version="$((major + 1)).0.0"
    ;;
  2)
    new_version="$major.$((minor + 1)).0"
    ;;
  3)
    new_version="$major.$minor.$((patch + 1))"
    ;;
  4)
    echo "Cancelled."
    exit 0
    ;;
  *)
    echo "Invalid choice." >&2
    exit 1
    ;;
esac

new_tag="v$new_version"

read -r -p "Create and push tag $new_tag? [y/N]: " confirm
if [[ ! "$confirm" =~ ^[Yy]$ ]]; then
  echo "Cancelled."
  exit 0
fi

git tag -a "$new_tag" -m "Release $new_tag"
git push origin "$new_tag"

echo "Tag $new_tag created and pushed."
