#!/bin/bash
# Pick a process from the process tree and show its details

# Indents every process below its parent.
process_tree() {
    ps -eo pid=,ppid=,comm= | awk '
        function show(pid, indent, i, n, list) {
            print indent pid " " name[pid]
            n = split(children[pid], list, " ")
            for (i = 1; i <= n; i++) show(list[i], indent "  ")
        }
        {
            pid = $1; parent[pid] = $2
            $1 = $2 = ""; sub(/^ +/, "")
            name[pid] = $0; order[++count] = pid
        }
        END {
            for (i = 1; i <= count; i++) {
                pid = order[i]
                if (parent[pid] != pid && parent[pid] in name)
                    children[parent[pid]] = children[parent[pid]] " " pid
                else
                    roots[++total] = pid
            }
            for (i = 1; i <= total; i++) show(roots[i], "")
        }'
}

# Names can contain slashes, so join the path with tabs instead.
PROCESS=$(process_tree | gum tree --output-delimiter $'\t' --header "Process:" --height 20) || exit

PROCESS=${PROCESS##*$'\t'}
ps -o pid,ppid,user,etime,args -p "${PROCESS%% *}"
