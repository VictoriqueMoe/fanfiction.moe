#!/usr/bin/env bash
set -euo pipefail
export LC_ALL=C.UTF-8

cd "$(dirname "$0")"

build_file="app/build.gradle.kts"

fail() {
    echo "Not released: $1" >&2
    exit 1
}

[ "$(git branch --show-current)" = "main" ] || fail "switch to main first."
[ -z "$(git status --porcelain -- .)" ] || fail "android/ has changes that are not committed."

git fetch --quiet origin main
[ "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)" ] || fail "main and GitHub differ. Push or pull first, then run this again."

current_version="$(grep -oP 'versionName = "\K[^"]+' "$build_file")"
current_code="$(grep -oP 'versionCode = \K\d+' "$build_file")"

echo "Current version: $current_version (code $current_code)"
read -rp "New version (x.x.x): " version

[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "the version must look like 1.2.3."
[ "$(printf '%s\n%s\n' "$current_version" "$version" | sort -V | tail -n 1)" = "$version" ] || fail "$version is older than $current_version."

tag="android-v$version"
! git rev-parse --quiet --verify "refs/tags/$tag" >/dev/null || fail "$tag already exists."

code=$((current_code + 1))
read -rp "Release $version (code $code) as $tag? (y/n): " answer
[ "$answer" = "y" ] || fail "cancelled."

sed -i "s/versionCode = $current_code/versionCode = $code/; s/versionName = \"$current_version\"/versionName = \"$version\"/" "$build_file"

if ! git diff --quiet -- "$build_file"; then
    git commit --quiet -m "android: bump version to $version" -- "$build_file"
fi

git tag "$tag"
git push --atomic origin main "$tag"

echo "Released $tag. GitHub is building it: https://github.com/VictoriqueMoe/fanfiction.moe/actions/workflows/android-release.yml"
