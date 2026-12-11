#!/usr/bin/env bash
set -euo pipefail
root="$(realpath "$1")"
meta="$(realpath "$2")"
while IFS= read -r -d '' recipe; do
  dir="$(dirname "$recipe")"
  relative="$(realpath --relative-to="$root" "$dir")"
  mkdir -p "$meta/$relative"
  docker run --rm --network none --read-only --cap-drop ALL \
    --security-opt no-new-privileges --user 65534:65534 \
    --tmpfs /tmp:exec,mode=1777 -e HOME=/tmp \
    --mount "type=bind,src=$dir,dst=/recipe,readonly" \
    archlinux:base-devel bash -euc 'work=$(mktemp -d); cp -R /recipe/. "$work/"; cd "$work"; makepkg --printsrcinfo' \
    > "$meta/$relative/.SRCINFO"
done < <(find "$root" -path "$root/.git" -prune -o -path "$root/.github" -prune -o -path "$root/public" -prune -o -path "$root/node_modules" -prune -o -type f -name PKGBUILD -print0)
