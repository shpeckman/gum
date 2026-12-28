package tree

import "strings"

const (
	noParent = -1
	tabStop  = 8
)

// node is an item of the tree. Nodes are stored in preorder, so the
// descendants of the node at index i are exactly the nodes in (i, end).
type node struct {
	label    string
	value    string
	depth    int
	parent   int
	end      int
	expanded bool
}

// entry is a parsed item. Its parent always precedes it, but siblings do not
// have to be adjacent.
type entry struct {
	label  string
	value  string
	parent int
}

// parseIndented nests lines by their leading whitespace. The value of each
// item is the labels of its ancestors and itself, joined by sep.
func parseIndented(lines []string, sep string) []node {
	type level struct{ indent, index int }

	entries := make([]entry, 0, len(lines))
	var open []level
	for _, line := range lines {
		label := strings.TrimSpace(line)
		if label == "" {
			continue
		}
		indent := indentWidth(line)
		for len(open) > 0 && open[len(open)-1].indent >= indent {
			open = open[:len(open)-1]
		}
		e := entry{label: label, value: label, parent: noParent}
		if len(open) > 0 {
			e.parent = open[len(open)-1].index
			e.value = entries[e.parent].value + sep + label
		}
		open = append(open, level{indent: indent, index: len(entries)})
		entries = append(entries, e)
	}
	return flatten(entries)
}

// parseDelimited nests lines by splitting them on sep, merging the prefixes
// they share. The value of each item is the part of the line leading up to it,
// verbatim, so leading and repeated delimiters are kept.
func parseDelimited(lines []string, sep string) []node {
	entries := make([]entry, 0, len(lines))
	seen := make(map[string]int, len(lines))
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		parent := noParent
		for start := 0; start < len(line); {
			end := len(line)
			if i := strings.Index(line[start:], sep); i >= 0 {
				end = start + i
			}
			if label := line[start:end]; strings.TrimSpace(label) != "" {
				value := line[:end]
				index, ok := seen[value]
				if !ok {
					index = len(entries)
					seen[value] = index
					entries = append(entries, entry{label: label, value: value, parent: parent})
				}
				parent = index
			}
			start = end + len(sep)
		}
	}
	return flatten(entries)
}

// flatten arranges entries in preorder, keeping siblings in input order.
func flatten(entries []entry) []node {
	first := make([]int, len(entries))
	next := make([]int, len(entries))
	for i := range first {
		first[i] = noParent
	}
	root := noParent
	// Prepending in reverse leaves every sibling list in input order.
	for i := len(entries) - 1; i >= 0; i-- {
		head := &root
		if p := entries[i].parent; p != noParent {
			head = &first[p]
		}
		next[i], *head = *head, i
	}

	type pending struct{ entry, parent, depth int }

	nodes := make([]node, 0, len(entries))
	stack := []pending{{entry: root, parent: noParent}}
	for len(stack) > 0 {
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.entry == noParent {
			continue
		}
		index := len(nodes)
		nodes = append(nodes, node{
			label:  entries[top.entry].label,
			value:  entries[top.entry].value,
			depth:  top.depth,
			parent: top.parent,
			end:    index + 1,
		})
		stack = append(stack,
			pending{entry: next[top.entry], parent: top.parent, depth: top.depth},
			pending{entry: first[top.entry], parent: index, depth: top.depth + 1},
		)
	}

	for i := len(nodes) - 1; i >= 0; i-- {
		if p := nodes[i].parent; p != noParent {
			nodes[p].end = max(nodes[p].end, nodes[i].end)
		}
	}
	return nodes
}

func indentWidth(line string) int {
	width := 0
	for _, r := range line {
		switch r {
		case ' ':
			width++
		case '\t':
			width += tabStop - width%tabStop
		default:
			return width
		}
	}
	return width
}
