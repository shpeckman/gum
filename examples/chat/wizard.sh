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

if missing intro; then
    echo '{"id": "intro", "type": "note", "message": "Welcome!", "description": "A few questions, and nothing is created for real."}'
elif missing name; then
    echo '{"id": "name", "message": "What is the project called?", "placeholder": "bubble-gum"}'
elif [ -z "$(answer name)" ]; then
    # Repeating a step with an error rejects its answer.
    echo '{"id": "name", "message": "What is the project called?", "placeholder": "bubble-gum", "error": "The project needs a name."}'
elif missing language; then
    echo '{"id": "language", "type": "choose", "message": "Which language?", "options": ["Go", "Rust", "Bash"]}'
elif [ "$(answer language)" != "Bash" ] && missing extras; then
    echo '{"id": "extras", "type": "choose", "limit": 0, "message": "Add anything?", "options": ["Tests", "Linter", "Dockerfile"]}'
elif missing directory; then
    echo '{"id": "directory", "type": "file", "directory": true, "message": "Where should it go?", "description": "Pick . for the directory shown."}'
elif missing git; then
    echo '{"id": "git", "type": "confirm", "message": "Create a git repository?"}'
else
    jq -c '{done: true, message: "Create \(.answers.name) in \(.answers.directory)?"}' <<< "$INPUT"
fi
