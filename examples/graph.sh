#!/bin/bash
# Runs the gum graph examples in the graph folder.
#
#   ./graph.sh              pick an example
#   ./graph.sh --all        run every example, one after another
#   ./graph.sh NAME...      run examples such as: pipeline services git
#   ./graph.sh --list       list the examples

DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/graph
ALL="All examples"
ABORTED=130

list() {
	local script
	for script in "$DIR"/*.sh; do
		echo "$(basename "$script" .sh): $(sed -n '2s/^# *//p' "$script")"
	done
}

run() {
	local name status failed=0
	for name in "$@"; do
		if [ ! -f "$DIR/$name.sh" ]; then
			echo "No example named $name, see $0 --list" >&2
			return 1
		fi
		gum style --foreground 212 --bold "graph/$name.sh"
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
		list
	} | gum choose --header "Run (esc to quit):" --height 10); do
		if [ "$choice" = "$ALL" ]; then
			run_all
		else
			run "${choice%%:*}"
		fi
		[ $? -eq "$ABORTED" ] && return "$ABORTED"
	done
	return 0
}

if ! gum graph --help >/dev/null 2>&1; then
	echo "The gum in your PATH has no graph command." >&2
	exit 1
fi

case "$1" in
"") menu ;;
-a | --all) run_all ;;
-l | --list) list ;;
-h | --help) sed -n '2,/^$/s/^# \{0,1\}//p' "$0" ;;
*) run "$@" ;;
esac
