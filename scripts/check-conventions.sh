#!/usr/bin/env bash
# Validates a pull request against the project conventions:
#   - branch name: fix/<name>, feat/<name> or breaking/<name>
#   - every commit subject and the pull request title follow Conventional Commits
#   - breaking/ branches contain a breaking change, fix/ and feat/ branches do not
#
# Pull requests by Dependabot (PR_AUTHOR=dependabot[bot]) use Dependabot's own
# branch names (dependabot/...) and may exceed the subject length, because
# Dependabot names the full module path.
#
# Usage: BRANCH=<head ref> PR_TITLE=<title> [PR_AUTHOR=<login>] scripts/check-conventions.sh <base-sha> <head-sha>
set -euo pipefail

base="$1"
head="$2"
branch="${BRANCH:?BRANCH is not set}"
title="${PR_TITLE:-}"
author="${PR_AUTHOR:-}"

types='feat|fix|perf|refactor|style|docs|test|build|ci|chore|revert'
max_description='{0,70}'
branch_re='^(fix|feat|breaking)/[a-z0-9._-]+$'
if [[ "$author" == "dependabot[bot]" ]]; then
  max_description='*'
  branch_re='^dependabot/[A-Za-z0-9._/-]+$'
fi
subject_re="^(${types})(\([a-z0-9._/-]+\))?(!)?: [^ ].${max_description}$"
failed=0

fail() {
  echo "::error::$1"
  failed=1
}

if [[ ! "$branch" =~ $branch_re ]]; then
  fail "Branch '${branch}' does not match fix/<name>, feat/<name> or breaking/<name> (lowercase, digits, '.', '_', '-')."
fi

if [[ -n "$title" && ! "$title" =~ $subject_re ]]; then
  fail "Pull request title '${title}' is not a Conventional Commit subject, for example 'fix: handle missing port'."
fi

has_breaking=0
while IFS= read -r sha; do
  subject="$(git log -1 --format=%s "$sha")"
  body="$(git log -1 --format=%b "$sha")"
  if [[ ! "$subject" =~ $subject_re ]]; then
    fail "Commit ${sha:0:7} '${subject}' is not a Conventional Commit subject (<type>[(scope)][!]: <description>, at most 72 characters; types: ${types//|/, })."
    continue
  fi
  if [[ -n "${BASH_REMATCH[3]}" ]] || grep -qE '^BREAKING[ -]CHANGE: ' <<<"$body"; then
    has_breaking=1
  fi
done < <(git rev-list --no-merges "${base}..${head}")

if [[ "$title" =~ $subject_re && -n "${BASH_REMATCH[3]}" ]]; then
  has_breaking=1
fi

case "$branch" in
  breaking/*)
    ((has_breaking)) || fail "Branch '${branch}' contains no breaking change. Mark it with '<type>!:' or a 'BREAKING CHANGE:' footer, or use a fix/ or feat/ branch."
    ;;
  fix/* | feat/* | dependabot/*)
    ((has_breaking == 0)) || fail "Branch '${branch}' contains a breaking change. Use a breaking/ branch."
    ;;
esac

if ((failed)); then
  echo "See CONTRIBUTING.md, section 'Branches and commits'."
  exit 1
fi
echo "Branch name, pull request title and commit messages follow the conventions."
