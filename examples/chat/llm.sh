#!/bin/bash
# Chat with a language model, using ollama or the command given as arguments
#
#   ./llm.sh                  the first model of ollama
#   ./llm.sh claude -p        any command that reads a prompt from stdin

if [ $# -eq 0 ]; then
    command -v ollama > /dev/null || {
        echo "Install ollama, or run: $0 COMMAND..." >&2
        exit 1
    }
    MODEL=$(ollama list | awk 'NR == 2 { print $1 }')
    [ -n "$MODEL" ] || {
        echo "ollama has no models, see: ollama pull" >&2
        exit 1
    }
    set -- ollama run "$MODEL"
fi

gum chat --header "Chat with $*" -- "$@"
