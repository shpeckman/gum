#!/bin/bash
# Pick a git branch, grouped by prefix, and show its last commits

git rev-parse --git-dir > /dev/null || exit

BRANCH=$(git for-each-ref --format '%(refname)' refs/heads refs/remotes |
    sed 's|^refs/||' |
    gum tree --delimiter / --expanded --header "Branch:" --height 15) || exit

if git rev-parse --quiet --verify "refs/$BRANCH" > /dev/null; then
    git --no-pager log --oneline --max-count 5 "refs/$BRANCH" --
else
    echo "$BRANCH is a group of branches"
fi
