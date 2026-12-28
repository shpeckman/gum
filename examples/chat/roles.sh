#!/bin/bash
# Chat with several roles, and save the chat with a command of your own
#
#   ./roles.sh                the first model of ollama
#   ./roles.sh claude -p      any command that reads a prompt from stdin
#
# Type @critic to select a role, or @critic MESSAGE to only ask it once.
# Type /save FILE to save the chat.

if [ "$1" = "role" ]; then
    # Reads the chat, and passes it on below the instructions of the role.
    INSTRUCTIONS=$2
    shift 2
    { printf '%s\n\n' "$INSTRUCTIONS" && cat; } | "$@"
    exit
fi

if [ $# -eq 0 ]; then
    MODEL=$(ollama list | awk 'NR == 2 { print $1 }')
    [ -n "$MODEL" ] || {
        echo "Install ollama and a model, or run: $0 COMMAND..." >&2
        exit 1
    }
    set -- ollama run "$MODEL"
fi

role() { printf '%q ' bash "$0" role "$@"; }

gum chat --header "Chat with $*" \
    --role "helper=$(role "Answer briefly." "$@")" \
    --role "critic=$(role "Point out what is wrong or missing in this chat, in a sentence or two." "$@")" \
    --slash 'save=cat > "${1:-chat.txt}" && echo "Saved to ${1:-chat.txt}"'
