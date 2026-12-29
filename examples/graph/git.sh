#!/bin/bash
# Pick a commit from all Git refs and show it

git rev-parse --git-dir >/dev/null || exit

COMMIT=$(gum graph \
	--all \
	--max-count 500 \
	--fields hash,timestamp,author,message \
	--timestamp "%Y-%m-%d %H:%M" \
	--header "Commit to show:") || exit

git show "$COMMIT"
