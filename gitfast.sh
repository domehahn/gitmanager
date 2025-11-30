#!/usr/bin/env bash
# Gitfast — POSIX/Bash script (first arg = commit message, optional second = branch, optional --pr)

set -u
usage() {
  echo "Usage: gitfast \"commit message\" [branch-name] [--pr]"
  echo "Examples:"
  echo "  gitfast \"initial commit\""
  echo "  gitfast \"initial commit\" my-feature-branch"
  echo "  gitfast \"initial commit\" my-feature-branch --pr"
  exit 1
}

if [ $# -lt 1 ]; then usage; fi

commit_msg="$1"
shift

branch_name=""
pr_flag=0

# parse remaining args: take first non --pr as branch name, --pr enables PR creation
for a in "$@"; do
  if [ "$a" = "--pr" ]; then
    pr_flag=1
  elif [ -z "$branch_name" ]; then
    branch_name="$a"
  fi
done

command -v git >/dev/null 2>&1 || { echo "✗ git not found in PATH"; exit 1; }

# detect default branch (prefer main, then master, otherwise current)
if git show-ref --verify --quiet refs/heads/main; then
  default_branch="main"
elif git show-ref --verify --quiet refs/heads/master; then
  default_branch="master"
else
  default_branch="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")"
  if [ -z "$default_branch" ]; then
    echo "⚠️ Could not detect default branch"; exit 1
  fi
fi

echo "🔍 Default branch detected: $default_branch"

# fetch and update default branch
echo "🔄 Fetching..."
git fetch --no-recurse-submodules --tags

echo "🔄 Checking out $default_branch..."
if ! git checkout "$default_branch"; then
  echo "✗ Failed to checkout $default_branch; continuing on current branch."
else
  git pull origin "$default_branch" || echo "⚠️ Pull may have failed or nothing to pull."
fi

# create or switch to provided branch if any
if [ -n "$branch_name" ]; then
  echo "🌿 Creating/switching to branch: $branch_name"
  if ! git checkout -b "$branch_name"; then
    echo "ℹ️ Branch creation failed; trying to checkout existing branch..."
    if ! git checkout "$branch_name"; then
      echo "✗ Could not switch to branch $branch_name. Aborting."
      exit 1
    fi
  fi
else
  current="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")"
  echo "ℹ️ No branch name given; operating on current branch: $current"
fi

# stage all changes
echo "➕ Staging all changes..."
git add . || echo "⚠️ git add returned non-zero status (continue)"

# commit (allow continuing if nothing to commit)
echo "💬 Committing: $commit_msg"
if ! git commit -m "$commit_msg"; then
  echo "ℹ️ No changes to commit or commit failed; continuing..."
fi

# determine active branch
active_branch="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "")"
echo "📌 Active branch: $active_branch"

# merge default branch into active branch if different
if [ "$active_branch" != "$default_branch" ]; then
  echo "🔀 Merging $default_branch → $active_branch"
  if ! git merge "$default_branch" --no-edit; then
    echo "⚠️ Merge returned non-zero status; resolve conflicts manually if any."
  fi
fi

# push with upstream
echo "📤 Pushing branch $active_branch to origin..."
if ! git push --set-upstream origin "$active_branch"; then
  echo "✗ Push failed; check remote, authentication or branch permissions."
  exit 1
fi

# optional PR creation using gh
if [ "$pr_flag" -eq 1 ]; then
  if command -v gh >/dev/null 2>&1; then
    echo "🔀 Creating Pull Request with gh..."
    gh pr create --fill || echo "⚠️ gh pr create returned non-zero status"
  else
    echo "⚠️ GitHub CLI (gh) not installed; cannot create PR."
  fi
fi

echo "✅ Done!"