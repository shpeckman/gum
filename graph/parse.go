package graph

import "strings"

const (
	recordSeparator = "\x00"
	fieldSeparator  = "\x00"
)

type commit struct {
	hash    string
	parents []string
	fields  []string
}

type row struct {
	graph  string
	commit int
}

// parseLog separates Git's graph prefix from the formatted commit on each
// record line. Lines between records are graph connectors.
func parseLog(output string, fieldCount int) ([]commit, []row) {
	var commits []commit
	var rows []row
	for _, line := range strings.Split(output, "\n") {
		prefix, record, ok := strings.Cut(line, recordSeparator)
		if !ok {
			if line != "" {
				rows = append(rows, row{graph: line, commit: -1})
			}
			continue
		}
		values := strings.Split(record, fieldSeparator)
		if len(values) != fieldCount+1 || values[0] == "" {
			continue
		}
		index := len(commits)
		commits = append(commits, commit{hash: values[0], fields: values[1:]})
		rows = append(rows, row{graph: prefix, commit: index})
	}
	return commits, rows
}
