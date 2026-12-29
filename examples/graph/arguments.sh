#!/bin/bash
# Pass JSON nodes as arguments instead of piping them on stdin

TASK=$(
	gum graph --no-color --header "Task:" \
		'{"id":"release","parents":["test","docs"],"label":"Release"}' \
		'{"id":"test","parents":["build"],"label":"Test"}' \
		'{"id":"docs","label":"Documentation"}' \
		'{"id":"build","label":"Build"}'
) || exit

echo "Selected task: $TASK"
