package main

import (
	"regexp"
	"slices"
	"strings"
)

type table [][]string

var (
	tableRule = regexp.MustCompile(`^[\s|:]*-[\s|:-]*$`)
	tableCell = regexp.MustCompile(`(?:\\\||[^|])*`)
)

func isTable(lines []string) bool { return len(lines) > 1 && tableRule.MatchString(lines[1]) }

func readTable(lines []string) table {
	var rows table
	for _, line := range slices.Delete(slices.Clone(lines), 1, 2) {
		rows = append(rows, readCells(line))
	}
	return rows
}

func readCells(line string) []string {
	inside := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "|"), "|")
	cells := tableCell.FindAllString(inside, -1)
	for index, cell := range cells {
		cells[index] = paintInline(strings.ReplaceAll(strings.TrimSpace(cell), `\|`, "|"))
	}
	return cells
}

func (t table) lines(columns int) []string {
	widths := t.widths(columns)
	if tableWidth(widths) > max(columns, 1) {
		return t.compactLines(columns)
	}
	var lines []string
	for _, row := range t {
		lines = append(append(lines, tableEdge("├", "┼", "┤", widths)), tableRow(row, widths)...)
	}
	lines[0] = tableEdge("┌", "┬", "┐", widths)
	return append(lines, tableEdge("└", "┴", "┘", widths))
}

func (t table) compactLines(columns int) []string {
	title := strings.Join(t[0], " · ")
	lines := append(wrapWords(bold.paint(title), columns), dim.paint(strings.Repeat("─", max(min(columns, textWidth(title)), 1))))
	for _, row := range t[1:] {
		lines = append(lines, wrapWords(strings.Join(row, " · "), columns)...)
	}
	return lines
}

func (t table) widths(columns int) []int {
	var widths []int
	for _, row := range t {
		widths = widened(widths, row)
	}
	for tableWidth(widths) > columns && slices.Max(widths) > 1 {
		widths[slices.Index(widths, slices.Max(widths))]--
	}
	return widths
}

func widened(widths []int, row []string) []int {
	widths = append(widths, make([]int, max(0, len(row)-len(widths)))...)
	for index, cell := range row {
		widths[index] = max(widths[index], textWidth(cell), 1)
	}
	return widths
}

func tableWidth(widths []int) int {
	total := 1
	for _, width := range widths {
		total += width + 3
	}
	return total
}

func tableEdge(left, middle, right string, widths []int) string {
	var parts []string
	for _, width := range widths {
		parts = append(parts, strings.Repeat("─", width+2))
	}
	return left + strings.Join(parts, middle) + right
}

func tableRow(row []string, widths []int) []string {
	cells, height := make([][]string, len(widths)), 0
	for index := range row {
		cells[index] = wrapWords(row[index], widths[index])
		height = max(height, len(cells[index]))
	}
	lines := make([]string, height)
	for line := range lines {
		lines[line] = tableLine(cells, widths, line)
	}
	return lines
}

func tableLine(cells [][]string, widths []int, line int) string {
	parts := make([]string, len(widths))
	for index, width := range widths {
		parts[index] = " " + padded(lineAt(cells[index], line), width) + " "
	}
	return "│" + strings.Join(parts, "│") + "│"
}

func lineAt(lines []string, index int) string {
	if index < len(lines) {
		return lines[index]
	}
	return ""
}

func padded(text string, width int) string {
	return text + strings.Repeat(" ", max(0, width-textWidth(text)))
}
