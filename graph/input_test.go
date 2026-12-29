package graph

import (
	"strings"
	"testing"
	"time"
)

func TestReadInput(t *testing.T) {
	items := []string{
		`{"id":"merge","parents":["main","side"],"label":"Merge branches"}`,
		`{"id":"main","parents":["base"],"label":"Main"}`,
		`{"id":"side","parents":["base"]}`,
		`{"id":"base"}`,
	}
	commits, err := readInput(items)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(commits), 4; got != want {
		t.Fatalf("expected %d nodes, got %d", want, got)
	}
	if commits[0].hash != "merge" || len(commits[0].parents) != 2 || commits[0].fields[0] != "Merge branches" {
		t.Errorf("unexpected merge node: %+v", commits[0])
	}
	if commits[2].fields[0] != "side" {
		t.Errorf("expected id as default label, got %+v", commits[2])
	}
}

func TestReadInputErrors(t *testing.T) {
	for name, input := range map[string]string{
		"invalid JSON":       `not json`,
		"missing id":         `{"label":"missing"}`,
		"duplicate id":       "{\"id\":\"a\"}\n{\"id\":\"a\"}",
		"self parent":        `{"id":"a","parents":["a"]}`,
		"duplicate parent":   `{"id":"a","parents":["b","b"]}`,
		"empty parent":       `{"id":"a","parents":[""]}`,
		"wrong order":        "{\"id\":\"a\"}\n{\"id\":\"b\",\"parents\":[\"a\"]}",
		"cycle":              "{\"id\":\"a\",\"parents\":[\"b\"]}\n{\"id\":\"b\",\"parents\":[\"a\"]}",
		"unknown is allowed": `{"id":"a","value":42}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := readInput([]string{input})
			if name == "unknown is allowed" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err == nil {
				t.Error("expected an error")
			}
		})
	}
}

func TestFormatRelativeTime(t *testing.T) {
	now := time.Date(2026, time.December, 29, 12, 0, 0, 0, time.UTC)
	for want, age := range map[string]time.Duration{
		"5s":  5 * time.Second,
		"24m": 24 * time.Minute,
		"7h":  7 * time.Hour,
		"3d":  3 * 24 * time.Hour,
		"5w":  5 * 7 * 24 * time.Hour,
		"3mo": 90 * 24 * time.Hour,
		"1y":  365 * 24 * time.Hour,
	} {
		if got := formatRelativeTime(now.Add(-age), now); got != want {
			t.Errorf("age %s: expected %q, got %q", age, want, got)
		}
	}
}

func TestFormatRefs(t *testing.T) {
	input := "HEAD -> main, origin/main, tag: v2.3.0"
	if want := "[main] [origin/main] [v2.3.0]"; formatRefs(input) != want {
		t.Errorf("expected %q, got %q", want, formatRefs(input))
	}
}

func TestWithSubjects(t *testing.T) {
	commits := []commit{
		{hash: "a", parents: []string{"b"}, fields: []string{"aaaa", "24m", "first"}},
		{hash: "b", fields: []string{"bbbb", "1h", "second"}},
	}
	fields := []string{"hash", "timestamp", "message"}
	rows := withSubjects(buildRows(commits, false), commits, fields)
	if rows[0].commit != 0 || rows[1].label != "first" || rows[1].labelCommit != 0 {
		t.Errorf("unexpected first subject row: %+v", rows)
	}
	if got, want := len(rows), 4; got != want {
		t.Fatalf("expected final root subject row, got %d rows", got)
	}
	if rows[3].label != "second" || rows[3].commit != -1 {
		t.Errorf("unexpected final subject row: %+v", rows[3])
	}
	for _, node := range commits {
		if len(node.fields) != 2 {
			t.Errorf("message was not removed from metadata: %+v", node.fields)
		}
	}
}

func TestBuildRowsLinear(t *testing.T) {
	commits := []commit{
		{hash: "a", parents: []string{"b"}},
		{hash: "b"},
	}
	rows := buildRows(commits, false)
	want := []string{"●  ", "│  ", "●  "}
	if len(rows) != len(want) {
		t.Fatalf("expected %d rows, got %d", len(want), len(rows))
	}
	for i, row := range rows {
		if row.graph != want[i] {
			t.Errorf("row %d: expected %q, got %q", i, want[i], row.graph)
		}
	}
	if rows[0].commit != 0 || rows[1].commit != -1 || rows[2].commit != 1 {
		t.Errorf("unexpected commit mapping: %+v", rows)
	}
}

func TestBuildRowsMergeAndRejoin(t *testing.T) {
	commits := []commit{
		{hash: "m", parents: []string{"a", "b"}},
		{hash: "a", parents: []string{"root"}},
		{hash: "b", parents: []string{"root"}},
		{hash: "root"},
	}
	rows := buildRows(commits, false)
	want := []string{
		"○    ",
		"├─╮  ",
		"● │  ",
		"│ │  ",
		"│ ●  ",
		"├─╯  ",
		"●    ",
	}
	if len(rows) != len(want) {
		t.Fatalf("expected %d rows, got %d", len(want), len(rows))
	}
	for i, row := range rows {
		if row.graph != want[i] {
			t.Errorf("row %d: expected %q, got %q", i, want[i], row.graph)
		}
	}
	if !strings.Contains(rows[1].graph, "─") {
		t.Error("expected a horizontal merge edge")
	}
}

func TestBuildRowsIndependentRoots(t *testing.T) {
	rows := buildRows([]commit{{hash: "a"}, {hash: "b"}}, false)
	if len(rows) != 2 {
		t.Fatalf("expected no connector between independent roots, got %+v", rows)
	}
	for _, row := range rows {
		if strings.Contains(row.graph, "│") || strings.Contains(row.graph, "─") {
			t.Errorf("independent roots should not connect: %q", row.graph)
		}
	}
}
