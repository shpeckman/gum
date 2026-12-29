package graph

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	edgeUp = 1 << iota
	edgeDown
	edgeLeft
	edgeRight
)

type graphCell struct {
	node string
	mask uint8
	lane int
}

type graphRow []graphCell

var laneColors = []string{"212", "42", "39", "214", "135", "51", "208", "118"}

func buildRows(commits []commit, color bool) []row {
	active := []string{}
	grids := make([]graphRow, 0, len(commits)*2-1)
	mapping := make([]int, 0, len(commits)*2-1)

	for index, current := range commits {
		lane := findLane(active, current.hash)
		if lane < 0 {
			lane = vacantLane(active, -1)
		}
		for len(active) <= lane {
			active = append(active, "")
		}

		line := newGraphRow(len(active))
		for i, id := range active {
			if id != "" {
				line.cell(i).mask = edgeUp | edgeDown
				line.cell(i).lane = i
			}
		}
		symbol := "●"
		if len(current.parents) > 1 {
			symbol = "○"
		}
		*line.cell(lane) = graphCell{node: symbol, lane: lane}
		for i, id := range active {
			if i != lane && id == current.hash {
				line.cell(i).mask = edgeUp
				line.connect(lane, i)
			}
		}
		grids = append(grids, line)
		mapping = append(mapping, index)

		next := append([]string(nil), active...)
		for i, id := range next {
			if id == current.hash {
				next[i] = ""
			}
		}
		parents := make([]int, len(current.parents))
		for i, parent := range current.parents {
			target := findLane(next, parent)
			if target < 0 {
				target = vacantLane(next, lane)
				for len(next) <= target {
					next = append(next, "")
				}
				next[target] = parent
			}
			parents[i] = target
		}

		hasEdges := false
		for _, id := range next {
			hasEdges = hasEdges || id != ""
		}
		if index+1 < len(commits) && hasEdges {
			connector := newGraphRow(len(next))
			for i, id := range next {
				if id != "" {
					connector.cell(i).mask = edgeDown
					if i < len(active) && active[i] == id && id != current.hash {
						connector.cell(i).mask |= edgeUp
					}
					connector.cell(i).lane = i
				}
			}
			for _, parent := range parents {
				connector.connect(lane, parent)
			}
			grids = append(grids, connector)
			mapping = append(mapping, -1)
		}
		active = next
	}

	width := 0
	for _, grid := range grids {
		width = max(width, len(grid))
	}
	rows := make([]row, len(grids))
	for i, grid := range grids {
		rows[i] = row{graph: grid.render(width, color), commit: mapping[i], labelCommit: -1}
	}
	return rows
}

func newGraphRow(lanes int) graphRow {
	cells := make(graphRow, lanes*2)
	for i := range cells {
		cells[i].lane = -1
	}
	return cells
}

func (r graphRow) cell(lane int) *graphCell { return &r[lane*2] }

func (r graphRow) connect(from, to int) {
	if from == to {
		r.cell(from).mask |= edgeUp | edgeDown
		return
	}
	direction := uint8(edgeRight)
	opposite := uint8(edgeLeft)
	step := 1
	if from > to {
		direction, opposite = opposite, direction
		step = -1
	}
	r.cell(from).mask |= edgeUp | direction
	r.cell(to).mask |= edgeDown | opposite
	for lane := from; lane != to; lane += step {
		next := lane + step
		if next != to {
			cell := r.cell(next)
			if cell.mask == 0 {
				cell.lane = from
			}
			cell.mask |= edgeLeft | edgeRight
		}
		gap := lane*2 + 1
		if step < 0 {
			gap = lane*2 - 1
		}
		r[gap].mask |= edgeLeft | edgeRight
		if r[gap].lane < 0 {
			r[gap].lane = from
		}
	}
}

func (r graphRow) render(width int, color bool) string {
	var out strings.Builder
	for i := 0; i < width; i++ {
		if i >= len(r) {
			out.WriteByte(' ')
			continue
		}
		cell := r[i]
		text := cellSymbol(cell)
		if color && text != " " {
			lane := cell.lane
			if lane < 0 {
				lane = i / 2
			}
			text = lipgloss.NewStyle().Foreground(lipgloss.Color(laneColors[lane%len(laneColors)])).Render(text)
		}
		out.WriteString(text)
	}
	out.WriteByte(' ')
	return out.String()
}

func cellSymbol(cell graphCell) string {
	if cell.node != "" {
		return cell.node
	}
	switch cell.mask {
	case edgeUp | edgeDown:
		return "│"
	case edgeLeft | edgeRight:
		return "─"
	case edgeUp | edgeLeft:
		return "╯"
	case edgeUp | edgeRight:
		return "╰"
	case edgeDown | edgeLeft:
		return "╮"
	case edgeDown | edgeRight:
		return "╭"
	case edgeUp | edgeDown | edgeLeft:
		return "┤"
	case edgeUp | edgeDown | edgeRight:
		return "├"
	case edgeUp | edgeLeft | edgeRight:
		return "┴"
	case edgeDown | edgeLeft | edgeRight:
		return "┬"
	case edgeUp | edgeDown | edgeLeft | edgeRight:
		return "┼"
	case edgeUp:
		return "╵"
	case edgeDown:
		return "╷"
	case edgeLeft:
		return "╴"
	case edgeRight:
		return "╶"
	default:
		return " "
	}
}

func withSubjects(rows []row, commits []commit, fields []string) []row {
	message := -1
	for i, field := range fields {
		if field == "message" {
			message = i
			break
		}
	}
	if message < 0 {
		return rows
	}
	rowByCommit := make(map[int]int, len(commits))
	for i, graphRow := range rows {
		if graphRow.commit >= 0 {
			rowByCommit[graphRow.commit] = i
		}
	}
	for i := range commits {
		label := commits[i].fields[message]
		commits[i].fields = append(commits[i].fields[:message:message], commits[i].fields[message+1:]...)
		if label == "" {
			continue
		}
		r := rowByCommit[i]
		graphRow := rows[r]
		if r+1 < len(rows) && rows[r+1].commit < 0 {
			rows[r+1].label = label
			rows[r+1].labelCommit = i
		} else {
			rows = append(rows, row{
				graph:       strings.Repeat(" ", lipgloss.Width(graphRow.graph)),
				commit:      -1,
				label:       label,
				labelCommit: i,
			})
		}
	}
	return rows
}

func findLane(lanes []string, id string) int {
	for i, lane := range lanes {
		if lane == id && id != "" {
			return i
		}
	}
	return -1
}

func vacantLane(lanes []string, preferred int) int {
	if preferred >= 0 && preferred < len(lanes) && lanes[preferred] == "" {
		return preferred
	}
	for i, id := range lanes {
		if id == "" {
			return i
		}
	}
	return len(lanes)
}
