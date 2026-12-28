#!/bin/bash
# Browse a JSON file, given as an argument, and print the picked value

command -v jq > /dev/null || {
    echo "This example needs jq." >&2
    exit 1
}

if [ -n "$1" ]; then
    JSON=$(cat -- "$1") || exit
else
    JSON='{
        "name": "bubble gum",
        "price": {"amount": 0.5, "currency": "USD"},
        "flavors": [
            {"name": "strawberry", "sweet": true},
            {"name": "mint", "sweet": false}
        ]
    }'
fi

KEY=$(jq -r 'paths | map(tostring) | join("/")' <<< "$JSON" |
    gum tree --delimiter / --header "Key:" --height 15) || exit

jq --arg key "$KEY" \
    'getpath(first(paths | select(map(tostring) | join("/") == $key)))' <<< "$JSON"
