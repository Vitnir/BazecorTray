#!/usr/bin/env bash
# Determines the next semantic version from the Conventional Commits on HEAD
# since the latest release tag (vMAJOR.MINOR.PATCH).
#
# Usage:
#   scripts/next-version.sh          prints key=value lines for $GITHUB_OUTPUT:
#                                    release=true|false, version=..., previous=...
#   scripts/next-version.sh --notes  prints Markdown release notes
#
# Bump rules:
#   type! or "BREAKING CHANGE:" footer  -> major
#   feat                                -> minor
#   fix, perf                           -> patch
#   anything else                       -> no release
set -euo pipefail

mode="${1:-}"

previous="$(git describe --tags --abbrev=0 --match 'v[0-9]*.[0-9]*.[0-9]*' 2>/dev/null || true)"
if [[ -n "$previous" ]]; then
  range="${previous}..HEAD"
else
  range="HEAD"
fi

type_re='^([a-z]+)(\([a-z0-9._/-]+\))?(!)?: (.+)$'
bump=0 # 0 none, 1 patch, 2 minor, 3 major
breaking=() features=() fixes=()

while IFS= read -r sha; do
  subject="$(git log -1 --format=%s "$sha")"
  body="$(git log -1 --format=%b "$sha")"
  short="${sha:0:7}"
  [[ "$subject" =~ $type_re ]] || continue
  type="${BASH_REMATCH[1]}"
  scope="${BASH_REMATCH[2]}"
  bang="${BASH_REMATCH[3]}"
  description="${BASH_REMATCH[4]}"
  entry="- ${scope:+**${scope:1:-1}:** }${description} (${short})"

  if [[ -n "$bang" ]] || grep -qE '^BREAKING[ -]CHANGE: ' <<<"$body"; then
    breaking+=("$entry")
    bump=3
    continue
  fi
  case "$type" in
    feat) features+=("$entry"); ((bump < 2)) && bump=2 ;;
    fix | perf) fixes+=("$entry"); ((bump < 1)) && bump=1 ;;
  esac
done < <(git rev-list --reverse --no-merges "$range")

if [[ "$mode" == "--notes" ]]; then
  section() {
    local title="$1"
    shift
    (($# == 0)) && return
    printf '## %s\n\n' "$title"
    printf '%s\n' "$@"
    printf '\n'
  }
  section "Breaking changes" "${breaking[@]}"
  section "Features" "${features[@]}"
  section "Fixes" "${fixes[@]}"
  exit 0
fi

base="${previous#v}"
base="${base:-0.0.0}"
IFS=. read -r major minor patch <<<"$base"
case "$bump" in
  3) major=$((major + 1)) minor=0 patch=0 ;;
  2) minor=$((minor + 1)) patch=0 ;;
  1) patch=$((patch + 1)) ;;
esac

if ((bump > 0)); then
  echo "release=true"
  echo "version=${major}.${minor}.${patch}"
else
  # Not a release: identify the build by the last release plus commit.
  echo "release=false"
  echo "version=${base}+$(git rev-parse --short HEAD)"
fi
echo "previous=${previous}"
