#!/bin/bash
# Pick a file of the git repository and page through it

git rev-parse --git-dir > /dev/null || exit

FILE=$(git ls-files | gum tree --delimiter / --header "View:" --height 20) || exit

if [ -f "$FILE" ]; then
    gum pager < "$FILE"
else
    echo "$FILE is a directory with $(git ls-files -- "$FILE" | wc -l) files"
fi
