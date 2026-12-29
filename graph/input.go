package graph

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"charm.land/gum/v2/internal/stdin"
)

type inputNode struct {
	ID      string   `json:"id"`
	Parents []string `json:"parents"`
	Label   string   `json:"label"`
}

func readInput(items []string) ([]commit, error) {
	input := strings.Join(items, "\n")
	if len(items) == 0 {
		var err error
		input, err = stdin.Read(stdin.StripANSI(false), stdin.KeepIndent(true))
		if err != nil {
			return nil, err
		}
	}

	var commits []commit
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(strings.NewReader(input))
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		var node inputNode
		if err := json.Unmarshal([]byte(text), &node); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if node.ID == "" {
			return nil, fmt.Errorf("line %d: id is required", line)
		}
		if seen[node.ID] {
			return nil, fmt.Errorf("line %d: duplicate id %q", line, node.ID)
		}
		seen[node.ID] = true
		parents := make(map[string]bool, len(node.Parents))
		for _, parent := range node.Parents {
			if parent == "" {
				return nil, fmt.Errorf("line %d: parent id cannot be empty", line)
			}
			if parent == node.ID {
				return nil, fmt.Errorf("line %d: node %q cannot be its own parent", line, node.ID)
			}
			if parents[parent] {
				return nil, fmt.Errorf("line %d: duplicate parent %q", line, parent)
			}
			parents[parent] = true
		}
		if node.Label == "" {
			node.Label = node.ID
		}
		commits = append(commits, commit{
			hash:    node.ID,
			parents: node.Parents,
			fields:  []string{node.Label},
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read graph: %w", err)
	}
	if len(commits) == 0 {
		return nil, errors.New("no nodes provided, see `gum graph --help`")
	}
	positions := make(map[string]int, len(commits))
	for i, node := range commits {
		positions[node.hash] = i
	}
	for i, node := range commits {
		for _, parent := range node.parents {
			if position, ok := positions[parent]; ok && position <= i {
				return nil, fmt.Errorf("node %q: parent %q must appear later in topological order", node.hash, parent)
			}
		}
	}
	return commits, nil
}

func useJSONInput(revisions []string) bool {
	if len(revisions) > 0 {
		return strings.HasPrefix(strings.TrimSpace(revisions[0]), "{")
	}
	return !stdin.IsEmpty()
}
