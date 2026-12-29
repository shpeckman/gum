package graph

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const fieldSeparator = "\x00"

type row struct {
	graph       string
	commit      int
	label       string
	labelCommit int
}

type commit struct {
	hash    string
	parents []string
	fields  []string
}

func parseGitLog(output string, fields []string, relativeTime bool, now time.Time) ([]commit, error) {
	var commits []commit
	for number, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		line = strings.TrimSuffix(line, "\r")
		if !strings.HasPrefix(line, fieldSeparator) {
			return nil, fmt.Errorf("unexpected git log record %d", number+1)
		}
		values := strings.Split(strings.TrimPrefix(line, fieldSeparator), fieldSeparator)
		if len(values) != len(fields)+2 || values[0] == "" {
			return nil, fmt.Errorf("invalid git log record %d", number+1)
		}
		node := commit{hash: values[0], parents: strings.Fields(values[1])}
		node.fields = append([]string(nil), values[2:]...)
		for i, field := range fields {
			switch field {
			case "timestamp":
				if relativeTime {
					seconds, err := strconv.ParseInt(node.fields[i], 10, 64)
					if err != nil {
						return nil, fmt.Errorf("invalid commit timestamp %q", node.fields[i])
					}
					node.fields[i] = formatRelativeTime(time.Unix(seconds, 0), now)
				}
			case "refs":
				node.fields[i] = formatRefs(node.fields[i])
			}
		}
		commits = append(commits, node)
	}
	if len(commits) == 0 {
		return nil, errors.New("no commits found")
	}
	return commits, nil
}

func formatRefs(value string) string {
	if value == "" {
		return ""
	}
	refs := strings.Split(value, ", ")
	formatted := make([]string, 0, len(refs))
	for _, ref := range refs {
		ref = strings.TrimPrefix(ref, "HEAD -> ")
		ref = strings.TrimPrefix(ref, "tag: ")
		if ref == "HEAD" {
			continue
		}
		formatted = append(formatted, "["+ref+"]")
	}
	return strings.Join(formatted, " ")
}

func formatRelativeTime(then, now time.Time) string {
	seconds := max(int64(now.Sub(then)/time.Second), 0)
	switch {
	case seconds < 60:
		return fmt.Sprintf("%ds", seconds)
	case seconds < 60*60:
		return fmt.Sprintf("%dm", seconds/60)
	case seconds < 24*60*60:
		return fmt.Sprintf("%dh", seconds/(60*60))
	case seconds < 7*24*60*60:
		return fmt.Sprintf("%dd", seconds/(24*60*60))
	case seconds < 60*24*60*60:
		return fmt.Sprintf("%dw", seconds/(7*24*60*60))
	case seconds < 365*24*60*60:
		return fmt.Sprintf("%dmo", seconds/(30*24*60*60))
	default:
		return fmt.Sprintf("%dy", seconds/(365*24*60*60))
	}
}
