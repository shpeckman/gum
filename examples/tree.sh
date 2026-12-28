#!/bin/bash
# Runs the gum tree examples in the tree folder.
#
#   ./tree.sh              pick examples from a menu
#   ./tree.sh --all        run every example, one after another
#   ./tree.sh NAME...      run the given examples, such as: deploy files
#   ./tree.sh --list       list the examples

DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/tree
ALL="All examples"
ABORTED=130

# Prints "name: description" for every example. The description is the comment
# on the second line of its script.
list() {
    local script
    for script in "$DIR"/*.sh; do
        echo "$(basename "$script" .sh): $(sed -n '2s/^# *//p' "$script")"
    done
}

# Runs the given examples. Cancelling one goes on with the next, ctrl+c stops.
run() {
    local name status failed=0
    for name in "$@"; do
        if [ ! -f "$DIR/$name.sh" ]; then
            echo "No example named $name, see $0 --list" >&2
            return 1
        fi
        gum style --foreground 212 --bold "tree/$name.sh"
        bash "$DIR/$name.sh"
        status=$?
        [ "$status" -eq "$ABORTED" ] && return "$ABORTED"
        [ "$status" -eq 0 ] || failed=1
        echo
    done
    return "$failed"
}

run_all() {
    local names=()
    while IFS=: read -r name _; do names+=("$name"); done < <(list)
    run "${names[@]}"
}

menu() {
    local choice
    while choice=$({
        echo "$ALL"
        list | sed 's/^/  /'
    } |
        gum tree --expanded --quiet-empty --header "Run (esc to quit):" --height 0); do
        if [ "$choice" = "$ALL" ]; then
            run_all
        else
            choice=${choice#"$ALL/"}
            run "${choice%%:*}"
        fi
        [ $? -eq "$ABORTED" ] && return "$ABORTED"
    done
    return 0
}

if ! gum tree --help > /dev/null 2>&1; then
    echo "The gum in your PATH has no tree command." >&2
    exit 1
fi

case "$1" in
    "") menu ;;
    -a | --all) run_all ;;
    -l | --list) list ;;
    -h | --help) sed -n '2,/^$/s/^# \{0,1\}//p' "$0" ;;
    *) run "$@" ;;
esac
