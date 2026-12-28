#!/bin/bash
# Set up a project by answering a few questions, needs jq
#
# gum runs this script with "step" for every step. It reads the answers so far
# and prints the next question.

if [ "$1" != "step" ]; then
    command -v jq > /dev/null || {
        echo "This example needs jq." >&2
        exit 1
    }
    ANSWERS=$(gum chat --json --header "New project" -- bash "$0" step) || exit
    echo "This would create:"
    jq . <<< "$ANSWERS"
    exit
fi

INPUT=$(cat)

missing() { jq -e --arg id "$1" '.answers | has($id) | not' <<< "$INPUT" > /dev/null; }
answer() { jq -r --arg id "$1" '.answers[$id]' <<< "$INPUT"; }

if missing name; then
    echo '{"id": "name", "message": "What is the project called?", "placeholder": "bubble-gum"}'
elif [ -z "$(answer name)" ]; then
    echo "The project needs a name, go back to enter one." >&2
    exit 1
elif missing language; then
    echo '{"id": "language", "type": "choose", "message": "Which language?", "options": ["Go", "Rust", "Bash"]}'
elif [ "$(answer language)" != "Bash" ] && missing extras; then
    echo '{"id": "extras", "type": "choose", "limit": 0, "message": "Add anything?", "options": ["Tests", "Linter", "Dockerfile"]}'
elif missing git; then
    echo '{"id": "git", "type": "confirm", "message": "Create a git repository?"}'
else
    jq -c '{done: true, message: "Create \(.answers.name)?"}' <<< "$INPUT"
fi
